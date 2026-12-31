package app

import (
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// Add next in the Add tie line form, with two routers. It saves, keeps the form and goes up by one number at each end.
// The name follows the source name or its own number. An end whose next number has a tie line, or does not exist, is
// blank, and the form says why. No press moves a control, and a second press in the same place adds nothing.
func TestChromeButtonsStayInPlaceTieLineAddNext(t *testing.T) {
	b := startBrowser(t, mouseFlags...)
	b.leave.Store(true)
	a, _ := twoNamedRouters(t, b, func(c *config.Config) {
		c.Routers[0].UID, c.Routers[1].UID = "ra", "rb"
		c.TieLines = []config.TieLine{{ID: "t1", Name: "Truck", From: config.Ref{Router: "ra", N: 13}, To: config.Ref{Router: "rb", N: 60}}}
	})
	stillWindow(b)
	ties := func() []config.TieLine { return a.r().cfg.TieLines }
	fill := func(from, to, name string) {
		t.Helper()
		b.eval(tieType + `('tieline-from', '` + from + `')`)
		b.eval(tieEnter + `('tieline-from')`)
		b.eval(tieType + `('tieline-to', '` + to + `')`)
		b.eval(tieEnter + `('tieline-to')`)
		if name != "" {
			b.eval(tieType + `('tieline-name', '` + name + `')`)
		}
	}
	const form = "#tielines-add-box"
	const says = `document.querySelector('.sode__tedit-err').textContent`
	const holds = `((f, t) => document.getElementById('tieline-from').value.split(' ')[0] === f && document.getElementById('tieline-to').value.split(' ')[0] === t)`

	b.eval(`document.getElementById('tieline-new').click(); true`)
	b.waitFor("the form", `document.activeElement?.id === 'tieline-from'`)
	// A router with no number is not an end: number 1 must not save.
	b.eval(tieType + `('tieline-from', 'A.')`)
	b.eval(tieEnter + `('tieline-from')`)
	b.waitFor("Enter after A. saves nothing", `document.querySelector('.sode__tedit-err').textContent === 'Not saved: choose a destination from the list.' && document.getElementById('tieline-from').value === 'A.'`)
	b.eval(`document.getElementById('tielines-app').scrollIntoView({ block: 'start', behavior: 'instant' }); true`)

	// The name that Sode filled follows the next source.
	fill("A.11", "B.11", "")
	first := b.eval(`document.getElementById('tieline-name').value`).(string)
	b.pressHoldsStill("Add next", form, "#tieline-add-next", holds+`('A.12', 'B.12') && `+says+` === 'Added `+first+`.'`)
	b.waitFor("the name of the next source, and the focus on Add next", `document.getElementById('tieline-name').value !== '`+first+`' && document.getElementById('tieline-name').value !== '' && document.activeElement.id === 'tieline-add-next'`)
	// The tip of Add next shows off the line that says what was added.
	b.call("Input.dispatchMouseEvent", map[string]any{"type": "mouseMoved", "x": 1, "y": 1})
	mouseTo(b, "#tieline-add-next")
	b.waitFor("the tip of Add next, clear of the message", tipShows("#tieline-add-next")+` && `+tipClearOf(`[document.querySelector('.sode__tedit-err')]`))
	b.shot("tip")

	// A typed name goes on from its number. A.14 has a tie line, so the From box is blank and has the focus.
	b.eval(tieType + `('tieline-name', 'TIE 09')`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 450))`) // pressguard.js
	b.pressHoldsStill("Add next, a typed name", form, "#tieline-add-next", holds+`('A.13', 'B.13') && document.getElementById('tieline-name').value === 'TIE 10'`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 450))`)
	b.pressHoldsStill("Add next, a number in use", form, "#tieline-add-next", holds+`('', 'B.14') && `+says+` === 'Added TIE 10. A.14 already has a tie line, Truck.' && document.activeElement.id === 'tieline-from'`)
	b.waitFor("the words are no error", `!document.querySelector('.sode__tedit-err').classList.contains('bl-note--error')`)
	if n := len(ties()); n != 4 {
		t.Fatalf("%d tie lines, want 4", n)
	}
	if x := ties()[3]; x.Name != "TIE 10" || x.From.N != 12 || x.To.N != 12 {
		t.Fatalf("the last tie line is %+v", x)
	}

	// The last destination of router A (the simulator has 120).
	b.eval(`new Promise((r) => setTimeout(() => r(true), 450))`)
	fill("A.120", "B.20", "END 1")
	b.pressHoldsStill("Add next, no next number", form, "#tieline-add-next", holds+`('', 'B.21') && `+says+` === 'Added END 1. A.121 does not exist.'`)

	// A refused save keeps what the form holds, and says so as an error.
	b.eval(`new Promise((r) => setTimeout(() => r(true), 450))`)
	fill("A.30", "B.30", "Truck")
	b.pressHoldsStill("Add next, a name in use", form, "#tieline-add-next", `/^Not saved: /.test(`+says+`) && `+holds+`('A.30', 'B.30')`)
	b.waitFor("the error is red", `document.querySelector('.sode__tedit-err').classList.contains('bl-note--error')`)

	// A double press adds one tie line.
	b.eval(tieType + `('tieline-name', 'DBL 1')`)
	b.eval(`new Promise((r) => setTimeout(() => r(true), 450))`)
	was := len(ties())
	realClick(b, "#tieline-add-next")
	b.waitFor("the first press", holds+`('A.31', 'B.31')`)
	realClick(b, "#tieline-add-next")
	b.eval(`new Promise((r) => setTimeout(() => r(true), 600))`)
	if n := len(ties()); n != was+1 {
		t.Errorf("a double press added %d tie lines", n-was)
	}

	// Edit has no Add next.
	b.eval(`document.querySelector('#tielines-list [data-id="t1"] [data-act="edit"]').click(); true`)
	b.waitFor("Edit has no Add next", `!!document.querySelector('.sode__trow--edit #tieline-add') && !document.getElementById('tieline-add-next')`)
	b.check()
}
