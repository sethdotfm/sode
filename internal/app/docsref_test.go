package app

import (
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
	"gopkg.in/yaml.v3"
)

// These checks hold the tables of docs/reference.md and docs/api.md to the code, both ways.

func readDoc(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("../../docs/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// docSection is the text under a heading, to the next heading of the same level or higher.
func docSection(t *testing.T, doc, heading string) string {
	t.Helper()
	_, rest, ok := strings.Cut(doc, "\n"+heading+"\n")
	if !ok {
		t.Fatalf("no heading %q", heading)
	}
	level := strings.Count(strings.Fields(heading)[0], "#")
	if end := regexp.MustCompile(`(?m)^#{1,` + strconv.Itoa(level) + `} `).FindStringIndex(rest); end != nil {
		rest = rest[:end[0]]
	}
	return rest
}

// tableRows gives the cells of each table row, without the header and its rule.
func tableRows(section string) [][]string {
	var out [][]string
	head := true
	for _, l := range strings.Split(section, "\n") {
		if !strings.HasPrefix(l, "|") {
			head = true
			continue
		}
		cells := strings.Split(strings.Trim(strings.ReplaceAll(l, `\|`, "\x00"), "| "), "|")
		for i := range cells {
			cells[i] = strings.TrimSpace(strings.ReplaceAll(cells[i], "\x00", "|"))
		}
		if strings.HasPrefix(cells[0], "---") {
			head = false
			continue
		}
		if !head {
			out = append(out, cells)
		}
	}
	return out
}

var codeSpan = regexp.MustCompile("`([^`]+)`")

func codeSpans(s string) []string {
	var out []string
	for _, m := range codeSpan.FindAllStringSubmatch(s, -1) {
		out = append(out, m[1])
	}
	return out
}

func sameWords(t *testing.T, what string, code, doc map[string]bool) {
	t.Helper()
	for k := range code {
		if !doc[k] {
			t.Errorf("%s: the doc lacks %s", what, k)
		}
	}
	for k := range doc {
		if !code[k] {
			t.Errorf("%s: the doc has %s, which the code does not have", what, k)
		}
	}
}

// goFiles calls fn with each Go file of dirs that is not a test.
func goFiles(t *testing.T, fn func(path string, f *ast.File), dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		names, _ := filepath.Glob(filepath.Join("../..", d, "*.go"))
		for _, name := range names {
			if strings.HasSuffix(name, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(token.NewFileSet(), name, nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			fn(filepath.Base(name), f)
		}
	}
}

func TestReferenceNamesEveryVariable(t *testing.T) {
	name := regexp.MustCompile(`\b(?:SODE|SIM)_[A-Z][A-Z0-9_]*\b`)
	code, doc := map[string]bool{}, map[string]bool{}
	whole := regexp.MustCompile(`^"(?:SODE|SIM)_[A-Z][A-Z0-9_]*"$`)
	goFiles(t, func(_ string, f *ast.File) {
		ast.Inspect(f, func(n ast.Node) bool {
			if l, ok := n.(*ast.BasicLit); ok && whole.MatchString(l.Value) {
				code[strings.Trim(l.Value, `"`)] = true
			}
			return true
		})
	}, "cmd/gearcheck", "cmd/sode", "cmd/swp08sim", "internal/app", "internal/config", "internal/logstore", "internal/swp08")
	for _, n := range name.FindAllString(readDoc(t, "reference.md"), -1) {
		doc[n] = true
	}
	if len(code) < 40 {
		t.Fatalf("only %d variables found in the code", len(code))
	}
	sameWords(t, "reference.md variables", code, doc)
}

// yamlKeys gives the YAML keys of a struct of the config file.
func yamlKeys[T any]() map[string]bool {
	out := map[string]bool{}
	for f := range reflect.TypeFor[T]().Fields() {
		if key, _, _ := strings.Cut(f.Tag.Get("yaml"), ","); key != "" && key != "-" {
			out[key] = true
		}
	}
	return out
}

func TestReferenceNamesEveryConfigKey(t *testing.T) {
	doc := docSection(t, readDoc(t, "reference.md"), "### Keys of config.yaml")
	top := yamlKeys[config.Config]()
	top["routers"] = true // MarshalYAML writes it
	top["end"] = true     // Save writes it
	for heading, code := range map[string]map[string]bool{
		"#### Top level":                 top,
		"#### Each entry of routers":     yamlKeys[config.Router](),
		"#### browserDefaults":           yamlKeys[config.DeviceDefaults](),
		"#### locks":                     yamlKeys[config.Locks](),
		"#### newUserDefaults":           yamlKeys[config.NewUserDefaults](),
		"#### api":                       yamlKeys[config.APISettings](),
		"#### Each entry of users":       yamlKeys[config.User](),
		"#### profile of a user":         yamlKeys[config.Profile](),
		"#### Each entry of apiClients":  yamlKeys[config.APIClient](),
		"#### rights and guestRights":    yamlKeys[config.Rights](),
		"#### Each entry of presets":     yamlKeys[config.Preset](),
		"#### Each entry of items":       yamlKeys[config.PresetItem](),
		"#### Each entry of filterSets":  yamlKeys[config.FilterSet](),
		"#### Each entry of tieLines":    yamlKeys[config.TieLine](),
		"#### A source or a destination": yamlKeys[config.Ref](),
	} {
		keys := map[string]bool{}
		for _, row := range tableRows(docSection(t, "\n"+doc, heading)) {
			for _, k := range codeSpans(row[0]) {
				keys[k] = true
			}
		}
		sameWords(t, "reference.md, "+heading, code, keys)
	}
}

func TestAPIGuideNamesEveryRoute(t *testing.T) {
	anyWord := regexp.MustCompile(`\bany\b`)
	code, doc := map[string]bool{}, map[string]bool{}
	scopes := map[string]string{}
	for _, r := range apiRoutes {
		k := r.Method + " " + strings.TrimPrefix(r.Path, apiBase)
		code[k], scopes[k] = true, r.Scope
	}
	for _, row := range tableRows(docSection(t, readDoc(t, "api.md"), "## Endpoints")) {
		want := map[string]bool{}
		open, anyKey := false, false
		for _, span := range codeSpans(row[0]) {
			k, _, _ := strings.Cut(span, "?")
			doc[k] = true
			switch s := scopes[k]; s {
			case scopeOpen:
				open = true
			case "":
				anyKey = true
			default:
				for _, one := range strings.Fields(s) {
					want[one] = true
				}
			}
		}
		got := map[string]bool{}
		for _, s := range codeSpans(row[1]) {
			got[s] = true
		}
		sameWords(t, "api.md, scope of "+row[0], want, got)
		if open != (row[1] == "none") || anyKey != anyWord.MatchString(row[1]) {
			t.Errorf("api.md: the scope of %s is %q", row[0], row[1])
		}
	}
	sameWords(t, "api.md routes", code, doc)
}

// notV1: the files that answer other paths than /api/v1, with codes of their own.
var notV1 = []string{"exportroute.go", "exportload.go", "ownexport.go", "ownimport.go", "importapply.go", "setuprestore.go", "stagelimits.go", "logdownload.go"}

// apiCodes gives each error code of /api/v1 with its statuses. A code is the string directly after the status in a call
// or a struct. The first three are in variables (apiTieProblemFor, nameTaken), so this list names them.
func apiCodes(t *testing.T) map[string]bool {
	t.Helper()
	status := map[string]string{"BadRequest": "400", "Unauthorized": "401", "Forbidden": "403", "NotFound": "404", "MethodNotAllowed": "405",
		"Conflict": "409", "RequestEntityTooLarge": "413", "UnsupportedMediaType": "415", "UnprocessableEntity": "422",
		"TooManyRequests": "429", "InternalServerError": "500", "ServiceUnavailable": "503"}
	word := regexp.MustCompile(`^"[a-z]+(?:_[a-z]+)*"$`)
	out := map[string]bool{"409 tie_line_needed": true, "409 no_path": true, "409 name_taken": true}
	pair := func(args []ast.Expr) {
		for i := 0; i+1 < len(args); i++ {
			a, b := args[i], args[i+1]
			if kv, ok := a.(*ast.KeyValueExpr); ok {
				a = kv.Value
			}
			if kv, ok := b.(*ast.KeyValueExpr); ok {
				b = kv.Value
			}
			num := ""
			switch a := a.(type) {
			case *ast.SelectorExpr:
				num = status[strings.TrimPrefix(a.Sel.Name, "Status")]
			case *ast.BasicLit:
				if a.Kind == token.INT && slices.Contains(slices.Collect(maps.Values(status)), a.Value) {
					num = a.Value
				}
			}
			if l, ok := b.(*ast.BasicLit); ok && num != "" && word.MatchString(l.Value) {
				out[num+" "+strings.Trim(l.Value, `"`)] = true
			}
		}
	}
	goFiles(t, func(path string, f *ast.File) {
		if slices.Contains(notV1, path) {
			return
		}
		ast.Inspect(f, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.CallExpr:
				pair(n.Args)
			case *ast.CompositeLit:
				pair(n.Elts)
			}
			return true
		})
	}, "internal/app")
	return out
}

func TestAPIGuideNamesEveryErrorCode(t *testing.T) {
	doc, names := map[string]bool{}, map[string]bool{}
	for _, row := range tableRows(docSection(t, readDoc(t, "api.md"), "## Errors")) {
		for _, c := range codeSpans(row[1]) {
			doc[row[0]+" "+c], names[c] = true, true
		}
	}
	sameWords(t, "api.md error codes", apiCodes(t), doc)

	var spec map[string]any
	if err := yaml.Unmarshal(openAPIFile, &spec); err != nil {
		t.Fatal(err)
	}
	enum := map[string]bool{}
	list, _ := dig(spec, "components", "schemas", "Error", "properties", "error", "properties", "code", "enum").([]any)
	for _, c := range list {
		enum[c.(string)] = true
	}
	sameWords(t, "openapi.yaml, the enum of Error.code", names, enum)
}

func jsonNames(t reflect.Type, out map[string]bool) {
	for f := range t.Fields() {
		key, _, _ := strings.Cut(f.Tag.Get("json"), ",")
		if f.Anonymous && key == "" {
			jsonNames(f.Type, out)
		} else if key != "" && key != "-" {
			out[key] = true
		}
	}
}

func TestOpenAPINamesEveryField(t *testing.T) {
	var spec map[string]any
	if err := yaml.Unmarshal(openAPIFile, &spec); err != nil {
		t.Fatal(err)
	}
	for schema, typ := range map[string]reflect.Type{
		"Entry":         reflect.TypeFor[logstore.Entry](),
		"Actor":         reflect.TypeFor[logstore.Actor](),
		"EntryHop":      reflect.TypeFor[logstore.TieHop](),
		"LogRow":        reflect.TypeFor[logstore.Sent](),
		"Route":         reflect.TypeFor[apiRouteRow](),
		"ProtectedRow":  reflect.TypeFor[apiProtectedRow](),
		"ProtectResult": reflect.TypeFor[apiProtectOut](),
		"TakeResult":    reflect.TypeFor[apiTakeOut](),
		"TiePath":       reflect.TypeFor[apiTiePath](),
		"TieHop":        reflect.TypeFor[apiTieHop](),
		"TieChain":      reflect.TypeFor[apiTieChain](),
		"Preset":        reflect.TypeFor[apiPreset](),
	} {
		code, doc := map[string]bool{}, map[string]bool{}
		jsonNames(typ, code)
		for k := range mapOf(dig(spec, "components", "schemas", schema, "properties")) {
			doc[k] = true
		}
		sameWords(t, "openapi.yaml, schema "+schema, code, doc)
	}
}

func TestAPIGuideNamesEveryToolScope(t *testing.T) {
	code, doc := map[string]bool{}, map[string]bool{}
	for _, tl := range mcpTools {
		scopes := strings.Fields(tl.scope)
		slices.Sort(scopes)
		code[tl.Name+" "+strings.Join(scopes, " ")] = true
	}
	for _, row := range tableRows(docSection(t, readDoc(t, "api.md"), "## MCP")) {
		if spans := codeSpans(row[0]); len(spans) == 1 && strings.HasPrefix(spans[0], "sode_") {
			scopes := codeSpans(row[len(row)-1])
			slices.Sort(scopes)
			doc[spans[0]+" "+strings.Join(scopes, " ")] = true
		}
	}
	sameWords(t, "api.md tools", code, doc)
}

// The Access table of the Docs' First setup page gives each Yes and No that the wizard shows. The words of its rows
// are held by web/test/docs.test.mjs.
func TestDocsAccessTable(t *testing.T) {
	b, err := os.ReadFile("../../web/docs/setup.html")
	if err != nil {
		t.Fatal(err)
	}
	_, part, _ := strings.Cut(string(b), `aria-label="Access preset table">`)
	part, _, _ = strings.Cut(part, "</table>")
	cell := regexp.MustCompile(`<td>(Yes|No)</td>`)
	var got [][]string
	for _, row := range strings.Split(part, "</tr>") {
		var r []string
		for _, m := range cell.FindAllStringSubmatch(row, -1) {
			r = append(r, m[1])
		}
		if r != nil {
			got = append(got, r)
		}
	}
	var want [][]string
	for _, key := range []string{"takeNoSignIn", "tieNoSignIn", "sharedNoSignIn", "panelLinks", "appsRead", "appsTake"} {
		var r []string
		for _, p := range config.AccessPresets {
			r = append(r, map[bool]string{true: "Yes", false: "No"}[setupRows(p.Values)[key]])
		}
		want = append(want, r)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("the Docs have %v, the wizard shows %v", got, want)
	}
}
