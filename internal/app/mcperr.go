package app

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

const (
	// mcpAnswerMax: AI apps cut a longer tool answer or put it in a file that the assistant does not read whole.
	mcpAnswerMax = 16 << 10
	// mcpListMax leaves room for the parts of an answer beside its rows.
	mcpListMax = 12 << 10
	// mcpRefusalMax: Claude Code cuts the middle out of an error text over about 11,000 characters.
	mcpRefusalMax = 8 << 10
	mcpCandidates = 20
)

// mcpRefusal is a refusal in the words of the tools: it names arguments and tools, never HTTP paths.
type mcpRefusal struct {
	Code       string      `json:"error"`
	Message    string      `json:"message"`
	Routers    []apiRouter `json:"routers,omitempty"`
	Candidates []mcpItem   `json:"candidates,omitempty"`
	More       int         `json:"more,omitempty"`
	// Routes: what a take through tie lines would change now (mcpties.go), cut to fit before it comes here.
	Routes []mcpTieRoute `json:"routes,omitempty"`
	Seen   string        `json:"seen,omitempty"`
}

func (r *mcpRefusal) Error() string { return r.Code + ": " + r.Message }

func toolRefuse(code, format string, args ...any) *mcpRefusal {
	return &mcpRefusal{Code: code, Message: fmt.Sprintf(format, args...)}
}

func badArg(format string, args ...any) *mcpRefusal {
	return toolRefuse("bad_argument", format, args...)
}

// mcpJSON leaves <, > and & as they are: an escaped name is longer and harder to read.
func mcpJSON(v any) []byte {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	if err := e.Encode(v); err != nil {
		return []byte(`{"error":"internal","message":"the answer could not be built"}`)
	}
	return bytes.TrimSpace(b.Bytes())
}

// mcpText is the text of a tool answer and whether it is an error. Its guard is the last stop: each tool cuts its
// own answer first.
func mcpText(t mcpTool, out any, err error) (string, bool) {
	if err != nil {
		var r *mcpRefusal
		if !errors.As(err, &r) {
			r = toolRefuse("internal", "Sode could not build the answer.")
		}
		b := mcpJSON(r)
		for len(b) > mcpRefusalMax && len(r.Routers)+len(r.Candidates) > 0 {
			c := *r
			c.More += (len(r.Routers)+1)/2 + (len(r.Candidates)+1)/2
			c.Routers, c.Candidates = r.Routers[:len(r.Routers)/2], r.Candidates[:len(r.Candidates)/2]
			r = &c
			b = mcpJSON(r)
		}
		if len(b) > mcpRefusalMax {
			b = mcpJSON(toolRefuse(r.Code, "%s", cut(r.Message, 1000)))
		}
		return string(b), true
	}
	b, raw := out.([]byte)
	if !raw {
		b = mcpJSON(out)
	}
	if b = bytes.TrimSpace(b); len(b) <= mcpAnswerMax {
		return string(b), false
	}
	if !t.Annotations.ReadOnly {
		return string(mcpJSON(map[string]string{"note": "Sode made the change, but the answer is too long to show. Do not send it again. Read the result with the read tools."})), false
	}
	return string(mcpJSON(toolRefuse("answer_too_long", "The answer is over %d KiB. Ask for less.", mcpAnswerMax>>10))), true
}

func cut(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n]) + "…"
	}
	return s
}

// fit gives the first rows that limit and budget (bytes) allow, and how many it left out. It takes what it used from
// budget.
func fit[T any](rows []T, limit int, budget *int) ([]T, int) {
	for i, r := range rows {
		n := len(mcpJSON(r)) + 1
		if i >= limit || n > *budget {
			return rows[:i], len(rows) - i
		}
		*budget -= n
	}
	return rows, 0
}

// shares divides one budget between lists, so a long first list never hides a later one.
type shares struct{ left, lists int }

func (s *shares) next() int {
	n := s.left / max(1, s.lists)
	s.left, s.lists = s.left-n, s.lists-1
	return n
}

func (s *shares) giveBack(n int) { s.left += max(0, n) }

// scopeRefusal names each scope of need that the key cannot use now, so the user can put all of them right at once.
func (x *mcpRun) scopeRefusal(need ...string) *mcpRefusal {
	var lacks []string
	off := ""
	for _, s := range need {
		switch {
		case x.cl.has(s):
		case slices.Contains(assistantLiveScopes, s) && x.cl.Key != nil && slices.Contains(x.cl.Key.Scopes, s):
			off = fmt.Sprintf("This key has the %q scope, but Assistant takes is off. An Administrator can turn it on in Settings > Access > API.", s)
		default:
			lacks = append(lacks, strconv.Quote(s))
		}
	}
	no := ""
	if len(lacks) > 0 {
		no = fmt.Sprintf("This key does not have the %s %s. The user can make a new assistant key in Settings > My user > My API keys.",
			strings.Join(lacks, " and "), plural(len(lacks), "scope", "scopes"))
	}
	return toolRefuse("scope", "%s", joinText(no, off))
}

func (x *mcpRun) refusalOf(rec *innerWriter) error {
	var b apiErrBody
	json.Unmarshal(rec.buf.Bytes(), &b)
	switch b.Error.Code {
	case "":
		return toolRefuse("internal", "Sode answered %d with no reason.", rec.code)
	case "scope":
		if _, s, ok := strings.Cut(b.Error.Message, `"`); ok {
			s, _, _ = strings.Cut(s, `"`)
			r := x.scopeRefusal(s)
			if !strings.HasPrefix(b.Error.Message, "this key lacks") { // panelScopeFail also says what to do
				r.Message = joinText("Nothing was saved: "+b.Error.Message+".", r.Message)
			}
			return r
		}
	case "rate_limited":
		return toolRefuse("rate_limited", "Too many calls in one minute. Wait %s seconds, then try again.", rec.h.Get("Retry-After"))
	case "router_needed":
		return x.routerRefusal("router_needed", "Sode has two or more routers. Send router with one of these UIDs.")
	case "unknown_router":
		return x.routerRefusal("unknown_router", "A router in the request is not a router UID of this Sode. Send one of these UIDs.")
	case "tie_lines_off":
		return toolRefuse("tie_lines_off", "Nothing was sent. A route goes from one router to another, and the user does not have the Use tie lines right. An Administrator can give it.")
	case "tie_line_changed", "tie_confirm_needed":
		return tieMoved(nil, "")
	case errPanelMoved.code:
		if b.Error.Message == errPanelMoved.msg { // other conflicts have the same code
			return toolRefuse(b.Error.Code, "Nothing was saved. Another change to the panel came first. Read the panel again with sode_get_panel, then send your change again.")
		}
	}
	return toolRefuse(b.Error.Code, "%s", b.Error.Message)
}

func (x *mcpRun) routerRefusal(code, msg string) error {
	list, err := x.routerList()
	if err != nil {
		return err
	}
	r := toolRefuse(code, "%s", msg)
	r.Routers = list
	return r
}

// checkArgs refuses an argument that the tool does not have, so a wrong word never gives an answer to a different
// question.
func checkArgs(schema, args map[string]any) error {
	props, _ := schema["properties"].(map[string]any)
	valid := slices.Sorted(maps.Keys(props))
	for _, k := range slices.Sorted(maps.Keys(args)) {
		p, ok := props[k].(map[string]any)
		if !ok {
			return unknownKey("the arguments", k, valid)
		}
		if args[k] == nil {
			delete(args, k)
			continue
		}
		if err := checkArg(k, p, args[k]); err != nil {
			return err
		}
	}
	need, _ := schema["required"].([]string)
	for _, k := range need {
		if s, isStr := args[k].(string); args[k] == nil || isStr && strings.TrimSpace(s) == "" {
			return badArg("Send %q. The arguments are %s.", k, strings.Join(valid, ", "))
		}
	}
	return nil
}

func checkArg(k string, p map[string]any, v any) error {
	ok := true
	switch p["type"] {
	case "string":
		_, ok = v.(string)
	case "object":
		_, ok = v.(map[string]any)
	case "array":
		_, ok = v.([]any)
	case "integer":
		f, num := v.(float64)
		if !num || f != math.Trunc(f) {
			return badArg("%s is a whole number.", k)
		}
		low, _ := p["minimum"].(int)
		high, has := p["maximum"].(int)
		if f < float64(low) || f > math.MaxInt32 || has && f > float64(high) {
			if has {
				return badArg("%s is %d to %d.", k, low, high)
			}
			return badArg("%s is %d or more.", k, low)
		}
	}
	if !ok {
		return badArg("%s must be of type %v.", k, p["type"])
	}
	if enum, has := p["enum"].([]string); has && !slices.Contains(enum, v.(string)) {
		return badArg("%s is one of: %s.", k, strings.Join(enum, ", "))
	}
	return nil
}

func unknownKey(where, k string, valid []string) *mcpRefusal {
	return badArg("%q is not known in %s. The valid names are: %s.", cut(k, 60), where, strings.Join(valid, ", "))
}

func onlyKeys(where string, m map[string]any, valid ...string) error {
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if !slices.Contains(valid, k) {
			return unknownKey(where, k, valid)
		}
	}
	return nil
}

func argStr(args map[string]any, k string) string {
	s, _ := args[k].(string)
	return strings.TrimSpace(s)
}

// argInt reads an argument that checkArgs passed.
func argInt(args map[string]any, k string, def int) int {
	if f, ok := args[k].(float64); ok {
		return int(f)
	}
	return def
}

func (x *mcpRun) limitOf(args map[string]any) int {
	p := x.tool.InputSchema["properties"].(map[string]any)["limit"].(map[string]any)
	return argInt(args, "limit", p["default"].(int))
}

func (x *mcpRun) canNames() bool { return x.cl.has(config.ScopeNames) }

func joinText(notes ...string) string {
	return strings.Join(slices.DeleteFunc(notes, func(s string) bool { return s == "" }), " ")
}

func isNotFound(err error) bool {
	var r *mcpRefusal
	return errors.As(err, &r) && r.Code == "not_found"
}

func whole(v any) (int, bool) {
	switch n := v.(type) {
	case json.Number:
		i, err := n.Int64()
		return int(i), err == nil && i >= math.MinInt32 && i <= math.MaxInt32
	default:
		return cellInt(n)
	}
}
