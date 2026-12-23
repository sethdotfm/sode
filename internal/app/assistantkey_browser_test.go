package app

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/sethdotfm/sode/internal/config"
)

// keysDlgFaults gives each part of the dialog that goes past its inner edge or is wider than its box.
const keysDlgFaults = `(() => {
	const body = document.querySelector('.sode__keys-dlg:has(#mykey-name) .sode-modal-body'), edge = body.getBoundingClientRect(), out = [];
	for (const e of body.querySelectorAll('*')) {
		if (!e.getClientRects().length || e.closest('.bl-sr-only, svg')) continue;
		const r = e.getBoundingClientRect();
		if (r.left < edge.left - 0.5 || r.right > edge.right + 0.5) out.push(e.tagName + '.' + e.className + ' ' + r.left.toFixed(1) + ' to ' + r.right.toFixed(1) + ' in ' + edge.left.toFixed(1) + ' to ' + edge.right.toFixed(1));
	}
	if (body.scrollWidth > body.clientWidth + 1) out.push('the body scrolls sideways');
	return out.join('; ');
})()`

// The assistant key in My API keys at 320 px and Scale 150, with the longest key name. The command shows with the switch and again
// beside the new key. It never holds the key.
func TestChromeAssistantKeyDialog(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.DeviceDefaults.Scale = "150" })
	srv := seamServer(t, a)
	sizeTo(b, 320, 800)
	b.open(srv.URL + "/#settings")
	signInSettings(b)
	b.waitFor("My API keys", `!!document.getElementById('account-keys')?.offsetParent`)
	b.eval(`document.getElementById('account-keys').click(); true`)
	b.waitFor("the dialog", `!!document.getElementById('mykey-name')?.offsetParent`)
	b.waitFor("no command yet", `!document.getElementById('mykey-command-copy').offsetParent`)
	b.eval(`document.getElementById('mykey-assistant').click(); true`)
	b.waitFor("the command", `!!document.getElementById('mykey-command-copy').offsetParent`)
	if f := b.eval(keysDlgFaults); f != "" {
		t.Errorf("with the scopes: %v", f)
	}
	b.eval(`document.getElementById('mykey-command-copy').scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	b.shot("command")

	name := "Studio assistant " + strings.Repeat("W", 40-len("Studio assistant "))
	typeField(b, "mykey-name", name)
	typeField(b, "mykey-pin", "1234")
	b.eval(`[...document.querySelectorAll('.sode__keys-dlg:has(#mykey-name) .sode-foot button')].find((x) => x.textContent.trim() === 'Make key').click(); true`)
	b.waitFor("the new key and its row", `!!document.querySelector('.sode__secret-key') && !!document.querySelector('.sode__key-row .bl-badge')`)
	if f := b.eval(keysDlgFaults); f != "" {
		t.Errorf("with the new key: %v", f)
	}
	b.eval(`document.querySelector('.sode__key-row').scrollIntoView({ block: 'start', behavior: 'instant' }); true`)
	b.shot("made")
	if b.eval(`(() => { const k = document.querySelector('.sode__secret-key').value; return k.startsWith('sode_') && [...document.querySelectorAll('.sode__command')].every((c) => !c.textContent.includes(k)); })()`) != true {
		t.Error("a command holds the key")
	}
	want := fmt.Sprintf(`read -rs SODE_KEY && claude mcp add --transport http sode "%s/api/v1/mcp" --header "Authorization: Bearer $SODE_KEY"; unset SODE_KEY`, srv.URL)
	b.eval(`window.__copied = ''; navigator.clipboard.writeText = async (t) => { window.__copied = t; }; document.getElementById('mykey-command-copy-new').click(); true`)
	b.waitFor("Copied", `document.getElementById('mykey-command-copy-new').closest('.sode__secret').querySelector('[role=status]').textContent === 'Copied.'`)
	if got := b.eval(`window.__copied`); got != want {
		t.Errorf("Copy gave %v, want %s", got, want)
	}
	// Plain HTTP on a studio network has no Clipboard API, so Copy selects the command and copies that.
	b.eval(`navigator.clipboard.writeText = async () => { throw new Error('no'); }; document.addEventListener('copy', () => (window.__copied = String(getSelection())), { once: true }); window.__copied = ''; document.getElementById('mykey-command-copy-new').scrollIntoView({ block: 'center', behavior: 'instant' }); true`)
	realClick(b, "#mykey-command-copy-new")
	b.waitFor("the copy without the Clipboard API", fmt.Sprintf(`window.__copied === %q`, want))
	b.check()
}

// A take by an assistant key has the AI badge in History and in the Communication Log. A take by a person's key has none.
func TestChromeAssistantBadgeInHistoryAndLog(t *testing.T) {
	b := startBrowser(t)
	a := simApp(t, startSim(t), func(c *config.Config) { c.API.AssistantTakes = true })
	srv := seamServer(t, a)
	person := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, person)
	ai := assistantKey(t, a, "Ana", append(slices.Clone(assistantDefaultScopes), config.ScopeTake))
	mcpDo(t, a, ai, "sode_take", map[string]any{"take": map[string]any{"routes": []any{map[string]any{"src": map[string]any{"n": 3}, "dst": map[string]any{"n": 4}}}}})
	if w := apiSend(a, "POST", "/api/v1/takes", person, `{"routes":[{"src":5,"dst":6}]}`); w.Code != 200 {
		t.Fatalf("the person's take: %d %s", w.Code, w.Body)
	}
	b.open(srv.URL + "/")
	b.waitFor("two History rows", `document.querySelectorAll('#history .sode__hist-row').length === 2`)
	if got := b.eval(`[...document.querySelectorAll('#history .sode__hist-row')].map((r) => r.querySelector('.sode__hist-ai')?.textContent || 'none').join()`); got != "none,AI" {
		t.Errorf("History badges, newest first: %v, want none,AI", got)
	}
	if gap := evalNum(b, `(() => { const ai = document.querySelector('#history .sode__hist-ai'), r = document.createRange(); r.selectNode(ai.previousSibling); return ai.getBoundingClientRect().left - r.getBoundingClientRect().right; })()`); gap < 2 {
		t.Errorf("the AI badge is %.1f px from the name before it, want a gap", gap)
	}
	b.shot("history")
	b.open(srv.URL + "/log")
	const rows = `[...document.querySelectorAll('#log-rows tr')].filter((r) => /take/i.test(r.textContent) && /API/.test(r.textContent))`
	b.waitFor("the takes in the log", rows+`.length >= 2`)
	b.shot("log")
	if got := b.eval(rows + `.map((r) => [...r.querySelectorAll('.bl-badge')].filter((x) => x.textContent === 'AI').length).join()`); got != "0,1" {
		t.Errorf("log badges, newest first: %v, want 0,1", got)
	}
	b.check()
}
