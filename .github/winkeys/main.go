// Command winkeys checks the preset keys (Alt+1 to Alt+9) in a real browser window on Windows. Each key goes through
// the operating system (SendInput), as from a keyboard. DevTools (Chrome, Edge) and WebDriver BiDi (Firefox) only read
// the page and never send a key. windows-keys.yml runs it. The folder name starts with a dot, so ./... leaves it out.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"image/color"
	"image/png"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	passed      = "passed"
	failed      = "failed"
	notPossible = "cannot be done here"
)

type result struct {
	Step   string `json:"step"`
	Status string `json:"status"`
	Note   string `json:"note"`
	Shot   string `json:"shot"`
}

// check is one run: the Sode tab is tab 10 of 11. Ctrl+1 to Ctrl+8 go to a tab by place and Ctrl+9 to the last one, so
// no digit that switches the tab can stay on Sode's.
type check struct {
	name     string
	b        browser
	sode     string // the browser's id of the Sode tab
	full     string // Sode with nine presets
	part     string // Sode with three presets: keys 4 to 9 are empty
	out      string
	mods     []key // what goes down with a digit: Alt, but Ctrl with -break tab
	altGr    key   // right Alt, but left Alt with -break tab
	results  []result
	problems []string
}

type pageState struct {
	Hidden  bool   `json:"hidden"`
	Focus   bool   `json:"focus"`
	Active  string `json:"active"`
	Confirm string `json:"confirm"`
	Boxes   string `json:"boxes"`
	Src     string `json:"src"`
	Dialogs int    `json:"dialogs"`
	Keys    []struct {
		Key     string `json:"key"`
		Code    string `json:"code"`
		Alt     bool   `json:"alt"`
		Shift   bool   `json:"shift"`
		Trusted bool   `json:"trusted"`
	} `json:"keys"`
}

// recorder notes each keydown that reaches the page. It changes nothing.
const recorder = `(() => {
	if (!window.winkeys) {
		window.winkeys = [];
		addEventListener('keydown', (e) => winkeys.push({ key: e.key, code: e.code, alt: e.altKey, shift: e.shiftKey, trusted: e.isTrusted }), true);
	}
	winkeys.length = 0;
	return '';
})()`

const readState = `JSON.stringify({
	hidden: document.hidden, focus: document.hasFocus(), active: document.activeElement?.id || '',
	confirm: document.getElementById('confirm')?.hidden === false ? document.getElementById('confirm').textContent.replace(/\s+/g, ' ') : '',
	boxes: ['src', 'dst', 'lvl'].map((id) => { const i = document.getElementById(id); return i ? i.value + ' ' + i.parentElement.textContent.replace(/\s+/g, ' ') : ''; }).join(' | '),
	src: document.getElementById('src')?.value || '',
	dialogs: document.querySelectorAll('.bl-modal-backdrop:not([hidden])').length,
	keys: window.winkeys || [],
})`

func main() {
	name := flag.String("browser", "", "chrome, edge or firefox")
	exe := flag.String("exe", "", "the browser's program")
	full := flag.String("full", "", "address of a Sode for nine presets")
	part := flag.String("part", "", "address of a Sode for three presets")
	out := flag.String("out", "", "folder for the screenshots and the results")
	brk := flag.String("break", "none", "tab: press Ctrl+digit and the left Alt instead, so that the check must fail")
	flag.Parse()
	log.SetFlags(log.Ltime | log.Lmicroseconds)

	c := &check{name: *name, full: *full, part: *part, out: *out, mods: []key{keyAlt}, altGr: keyAltGr}
	if *brk == "tab" {
		c.mods, c.altGr = []key{keyCtrl}, keyAlt
	}
	must(os.MkdirAll(c.out, 0o755))
	must(seedPresets(c.full, 9))
	must(seedPresets(c.part, 3))

	plain := plainPages()
	var urls []string
	for i := 1; i <= 11; i++ {
		if i == 10 {
			urls = append(urls, c.full)
			continue
		}
		urls = append(urls, fmt.Sprintf("%s/%d", plain, i))
	}
	b, err := startBrowser(*name, *exe, urls)
	must(err)
	c.b = b
	c.sode = c.waitTab(c.full)

	c.ready()
	c.controls(c.waitTab(plain + "/2"))
	c.previews()
	c.fills()
	c.bareAlt()
	c.altGrKeys()
	c.emptyKeys()
	if !c.report() {
		os.Exit(1)
	}
}

func must(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

// plainPages serves pages with no key handler, titled Tab 1 to Tab 11.
func plainPages() string {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	must(err)
	go http.Serve(ln, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		t := "Tab " + strings.TrimPrefix(r.URL.Path, "/")
		fmt.Fprintf(w, "<!doctype html><title>%s</title><h1>%s</h1>", t, t)
	}))
	return "http://" + ln.Addr().String()
}

// until polls ok for up to d.
func until(d time.Duration, ok func() bool) bool {
	for end := time.Now().Add(d); ; time.Sleep(50 * time.Millisecond) {
		if ok() {
			return true
		}
		if time.Now().After(end) {
			return false
		}
	}
}

func (c *check) waitTab(url string) string {
	id := ""
	if !until(30*time.Second, func() bool { id, _ = c.b.find(url); return id != "" }) {
		c.stop("the browser has no tab at " + url)
	}
	return id
}

// stop ends the run as failed.
func (c *check) stop(why string) {
	screenshot(filepath.Join(c.out, "stopped.png"))
	c.add(result{"The run stopped, and the steps after it did not run", failed, fmt.Sprintf("%s (window in front: %q)", why, frontTitle()), "stopped.png"})
	c.report()
	os.Exit(1)
}

func (c *check) eval(tab, js string) string {
	s, err := c.b.eval(tab, js)
	if err != nil {
		c.stop("reading the page: " + err.Error())
	}
	return s
}

func (c *check) state(tab string) pageState {
	var s pageState
	if err := json.Unmarshal([]byte(c.eval(tab, readState)), &s); err != nil {
		c.stop("reading the page: " + err.Error())
	}
	return s
}

// onSode reads the tab from two places: the title of the window in front, and the page.
func (c *check) onSode() bool {
	return strings.HasPrefix(frontTitle(), "Sode") && !c.state(c.sode).Hidden
}

func (c *check) toSode() {
	for range 3 {
		press(keyEsc)
		press(key9, keyCtrl)
		until(2*time.Second, func() bool { return strings.HasPrefix(frontTitle(), "Tab 11") })
		press(keyPgUp, keyCtrl)
		if until(2*time.Second, c.onSode) {
			return
		}
	}
	c.stop("Ctrl+9 and Ctrl+Page Up do not reach the Sode tab")
}

// ready brings the browser and the Sode tab to the front, with the focus in the Source box and a chip on each key.
func (c *check) ready() {
	if !until(20*time.Second, bringToFront) {
		c.stop("the browser window does not come to the front")
	}
	c.toSode()
	c.waitChips(9)
	c.focusSource()
}

func (c *check) waitChips(n int) {
	js := `String(document.querySelectorAll('#patch-view [data-preset-key]').length)`
	if !until(20*time.Second, func() bool { return c.eval(c.sode, js) == fmt.Sprint(n) }) {
		c.stop(fmt.Sprintf("the Presets strip does not show %d chips, but %s", n, c.eval(c.sode, js)))
	}
	c.eval(c.sode, recorder)
}

// focusSource clicks the Source box with the pointer, so the page has the focus and not the address bar.
func (c *check) focusSource() {
	var p struct{ X, Y float64 }
	must(json.Unmarshal([]byte(c.eval(c.sode, `(() => {
		document.getElementById('src').scrollIntoView({ block: 'center' });
		const r = document.getElementById('src').getBoundingClientRect(), d = devicePixelRatio;
		return JSON.stringify({ X: (screenX + (outerWidth - innerWidth) / 2 + r.left + r.width / 2) * d, Y: (screenY + outerHeight - innerHeight + r.top + r.height / 2) * d });
	})()`)), &p))
	click(int(p.X), int(p.Y))
	if !until(3*time.Second, func() bool { s := c.state(c.sode); return s.Focus && s.Active == "src" }) {
		c.stop(fmt.Sprintf("a click at %.0f,%.0f does not focus the Source box: %+v", p.X, p.Y, c.state(c.sode)))
	}
}

// digit presses a digit with mods and waits until the page has it. false: it never reached the page as a real key.
func (c *check) digit(n int, mods ...key) bool {
	c.eval(c.sode, recorder)
	press(keyDigit(n), mods...)
	return until(time.Second, func() bool {
		for _, k := range c.state(c.sode).Keys {
			if k.Code == fmt.Sprintf("Digit%d", n) && k.Trusted {
				log.Printf("  the page got key %q (%s), alt %v, shift %v", k.Key, k.Code, k.Alt, k.Shift)
				return true
			}
		}
		return false
	})
}

func (c *check) bad(format string, a ...any) {
	p := fmt.Sprintf(format, a...)
	log.Print("  ", p)
	c.problems = append(c.problems, p)
}

// stillOnSode notes a switch of the tab and goes back.
func (c *check) stillOnSode(what string) {
	if !c.onSode() {
		c.bad("%s: the browser went to %q", what, frontTitle())
		c.toSode()
	}
}

func (c *check) done(step, shot, note string) {
	r := result{Step: step, Status: passed, Note: note, Shot: shot}
	if len(c.problems) > 0 {
		r.Status, r.Note = failed, strings.Join(c.problems, "; ")
	}
	c.add(r)
}

func (c *check) add(r result) {
	log.Printf("%s: %s (%s)", r.Step, r.Status, r.Note)
	c.results = append(c.results, r)
	c.problems = nil
}

// shot saves the screen and refuses a blank picture, as a locked desktop gives.
func (c *check) shot(name string) string {
	path := filepath.Join(c.out, name)
	screenshot(path)
	f, err := os.Open(path)
	must(err)
	defer f.Close()
	img, err := png.Decode(f)
	must(err)
	colors, r := map[color.Color]bool{}, img.Bounds()
	for y := r.Min.Y; y < r.Max.Y; y += 5 {
		for x := r.Min.X; x < r.Max.X; x += 5 {
			colors[img.At(x, y)] = true
		}
	}
	log.Printf("  %s: %dx%d, %d colors, window in front %q", name, r.Dx(), r.Dy(), len(colors), frontTitle())
	if len(colors) < 16 {
		c.bad("%s is blank", name)
	}
	return name
}

var menuTakesFocus bool

// controls proves on a page with no key handler that a switch of the tab and the focus of the menu would be seen.
func (c *check) controls(plain string) {
	press(keyDigit(2), keyCtrl)
	if !until(3*time.Second, func() bool { return strings.HasPrefix(frontTitle(), "Tab 2") && c.state(c.sode).Hidden }) {
		c.stop("Ctrl+2 does not switch the tab, so this check cannot see a switch")
	}
	c.eval(plain, recorder)
	typed := func() bool {
		was := len(c.state(plain).Keys)
		press(keyQ)
		return until(700*time.Millisecond, func() bool {
			ks := c.state(plain).Keys
			return len(ks) > was && ks[len(ks)-1].Code == "KeyQ"
		})
	}
	if !typed() {
		c.stop("a letter does not reach the plain page")
	}
	press(keyDigit(3), keyAlt)
	switched := until(time.Second, func() bool { return !strings.HasPrefix(frontTitle(), "Tab 2") })
	log.Printf("control: on a plain page Alt+3 switches the tab: %v", switched)
	if switched {
		press(keyDigit(2), keyCtrl)
		until(2*time.Second, func() bool { return strings.HasPrefix(frontTitle(), "Tab 2") })
	}
	press(keyAlt)
	time.Sleep(300 * time.Millisecond)
	shot := c.shot("0-control-alt-on-a-plain-page.png")
	menuTakesFocus = !typed()
	note := fmt.Sprintf("Ctrl+2 switches the tab and the check sees it. On a plain page, Alt+3 switches the tab: %v. A bare Alt moves the focus to the menu: %v", switched, menuTakesFocus)
	press(keyEsc)
	press(keyEsc)
	c.toSode()
	c.focusSource()
	c.done("Control: the check can see a fault", shot, note)
}

func (c *check) previews() {
	shot := ""
	for _, box := range []bool{true, false} {
		for n := 1; n <= 9; n++ {
			what := fmt.Sprintf("Alt+%d", n)
			if !box {
				what += " with no box in focus"
				c.eval(c.sode, `document.activeElement?.blur(), ''`)
			}
			if !c.digit(n, c.mods...) {
				c.bad("%s: the page did not get the key", what)
			}
			if !until(2*time.Second, func() bool { return strings.Contains(c.state(c.sode).Confirm, presetName(n)) }) {
				c.bad("%s: no preview of %s", what, presetName(n))
			}
			if shot == "" || n == 9 && box {
				shot = c.shot("1-preview.png")
			}
			c.stillOnSode(what)
			if c.state(c.sode).Confirm != "" { // with no dialog, Esc starts keyboard mode
				press(keyEsc)
				if !until(2*time.Second, func() bool { return c.state(c.sode).Confirm == "" }) {
					c.bad("%s: Esc does not close the preview", what)
					c.eval(c.sode, `document.getElementById('confirm-cancel').click(), ''`)
				}
			}
		}
		c.focusSource()
	}
	c.done("Alt+1 to Alt+9 open the preview, and the tab stays", shot, "9 keys, with the focus in the Source box and with no focus")
}

func (c *check) fills() {
	shot := ""
	for n := 1; n <= 9; n++ {
		what := fmt.Sprintf("Alt+Shift+%d", n)
		if !c.digit(n, append([]key{keyShift}, c.mods...)...) {
			c.bad("%s: the page did not get the key", what)
		}
		if !until(2*time.Second, func() bool {
			s := c.state(c.sode)
			return strings.Contains(s.Boxes, srcName(n)) && strings.Contains(s.Boxes, dstName(n))
		}) {
			c.bad("%s: the boxes do not hold %s and %s, but %q", what, srcName(n), dstName(n), c.state(c.sode).Boxes)
		}
		if s := c.state(c.sode); s.Confirm != "" {
			c.bad("%s: a preview is open", what)
			press(keyEsc)
		}
		if shot == "" || n == 9 {
			shot = c.shot("2-fill.png")
		}
		c.stillOnSode(what)
	}
	c.done("Alt+Shift+digit fills the boxes", shot, "9 keys")
}

// clean loads Sode again, so that the boxes are empty.
func (c *check) clean(url string, chips int) {
	c.eval(c.sode, `window.winkeysOld = true, location.href = `+fmt.Sprintf("%q", url)+`, ''`)
	until(10*time.Second, func() bool {
		s, err := c.b.eval(c.sode, `String(!window.winkeysOld && location.href === `+fmt.Sprintf("%q", url)+` && document.readyState === 'complete')`)
		return err == nil && s == "true"
	})
	c.waitChips(chips)
	c.focusSource()
}

// typesInSource types q through the operating system. The menu bar would take it if it had the focus.
func (c *check) typesInSource() bool {
	press(keyQ)
	ok := until(time.Second, func() bool { return c.state(c.sode).Src == "q" })
	press(keyBackspace)
	return until(time.Second, func() bool { return c.state(c.sode).Src == "" }) && ok
}

func (c *check) bareAlt() {
	c.clean(c.full, 9)
	if !c.typesInSource() {
		c.stop("a letter does not reach the Source box")
	}
	shot := ""
	for i := 1; i <= 3; i++ {
		press(keyAlt)
		time.Sleep(300 * time.Millisecond) // the menu takes the focus after the release
		if shot == "" {
			shot = c.shot("3-bare-alt.png")
		}
		if s := c.state(c.sode); !s.Focus || s.Active != "src" {
			c.bad("press %d: the focus left the Source box (page focus %v, on %q)", i, s.Focus, s.Active)
		}
		if !c.typesInSource() {
			c.bad("press %d: a letter typed after Alt does not reach the Source box", i)
			press(keyEsc)
			press(keyEsc)
			c.clean(c.full, 9)
		}
	}
	step := "A bare Alt does not move the focus to the menu"
	if !menuTakesFocus && len(c.problems) == 0 {
		c.add(result{step, notPossible, "a bare Alt does not move the focus to the menu on a plain page here either", shot})
		return
	}
	c.done(step, shot, "3 presses, each with a letter after it")
}

func (c *check) altGrKeys() {
	c.clean(c.full, 9)
	step := "AltGr+digit on a German layout fires no key"
	if err := useGerman(); err != nil {
		c.add(result{step, notPossible, err.Error(), c.shot("4-altgr.png")})
		return
	}
	// The characters on AltGr of a German keyboard. The other digits have none.
	chars := map[int]string{2: "²", 3: "³", 7: "{", 8: "[", 9: "]"}
	shot, typed := "", 0
	for n := 1; n <= 9; n++ {
		what := fmt.Sprintf("AltGr+%d", n)
		before := c.state(c.sode).Boxes
		if !c.digit(n, c.altGr) {
			c.bad("%s: the page did not get the key", what)
		}
		time.Sleep(400 * time.Millisecond) // nothing must happen, so there is nothing to wait for
		s := c.state(c.sode)
		if shot == "" || n == 7 {
			shot = c.shot("4-altgr.png")
		}
		if s.Confirm != "" {
			c.bad("%s: the preview opened", what)
			press(keyEsc)
			until(2*time.Second, func() bool { return c.state(c.sode).Confirm == "" })
		} else if s.Src != chars[n] {
			c.bad("%s: the Source box holds %q, not %q", what, s.Src, chars[n])
		} else if s.Src == "" && s.Boxes != before {
			c.bad("%s: the boxes changed", what)
		}
		if s.Src != "" {
			typed++
			press(keyBackspace)
			until(time.Second, func() bool { return c.state(c.sode).Src == "" })
		}
		c.stillOnSode(what)
	}
	if !c.typesInSource() {
		c.bad("a letter typed after AltGr does not reach the Source box")
	}
	c.done(step, shot, fmt.Sprintf("9 keys, %d of them typed their character", typed))
}

func (c *check) emptyKeys() {
	c.clean(c.part, 3)
	shot := ""
	for n := 4; n <= 9; n++ {
		what := fmt.Sprintf("Alt+%d", n)
		before := c.state(c.sode)
		if !c.digit(n, c.mods...) {
			c.bad("%s: the page did not get the key", what)
		}
		time.Sleep(400 * time.Millisecond) // nothing must happen, so there is nothing to wait for
		if shot == "" {
			shot = c.shot("5-empty-key.png")
		}
		c.stillOnSode(what)
		if s := c.state(c.sode); s.Dialogs != 0 || s.Boxes != before.Boxes || s.Active != before.Active {
			c.bad("%s: the page changed from %+v to %+v", what, before, s)
		}
	}
	// The same page has presets on keys 1 to 3, so an empty key is not a dead page.
	if c.digit(3, keyAlt); !until(2*time.Second, func() bool { return strings.Contains(c.state(c.sode).Confirm, presetName(3)) }) {
		c.bad("Alt+3 on the same page: no preview of %s", presetName(3))
	}
	c.done("Alt+digit on an empty key does nothing, and the tab stays", shot, "keys 4 to 9, with presets on 1 to 3")
}

// report writes the results and tells if no step failed.
func (c *check) report() bool {
	ok, browser := true, c.name
	md := fmt.Sprintf("### %s %s\n\n| Step | Result | Note |\n|---|---|---|\n", browser, c.b.version())
	for _, r := range c.results {
		ok = ok && r.Status != failed
		if r.Status == notPossible {
			fmt.Printf("::warning title=%s::%s: %s, because %s\n", browser, r.Step, r.Status, r.Note)
		}
		if r.Status == failed {
			fmt.Printf("::error title=%s::%s: %s\n", browser, r.Step, r.Note)
		}
		md += fmt.Sprintf("| %s | %s | %s |\n", r.Step, r.Status, strings.ReplaceAll(r.Note, "|", "\\|"))
	}
	must(os.WriteFile(filepath.Join(c.out, "results.md"), []byte(md), 0o644))
	fmt.Print(md)
	if p := os.Getenv("GITHUB_STEP_SUMMARY"); p != "" {
		must(os.WriteFile(p, []byte(md), 0o644))
	}
	return ok
}
