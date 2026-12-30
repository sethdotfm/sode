package app

import (
	"fmt"
	"testing"
	"time"
)

// It checks each line of the update banner, alone and with a status over it. All of the text shows in the row. The
// buttons keep their size and place, and no cell moves.
const footFits = `import('/panelupdate.js').then(({ bannerLine }) => {
	const $ = (id) => document.getElementById(id);
	const foot = $('panel-foot'), status = $('panel-status'), text = $('panel-update-text'), body = document.querySelector('#panel-update .sode__banner-body');
	const btns = [$('panel-snooze'), $('panel-apply')];
	const cells = () => [...document.querySelectorAll('.sode-panel__cell, .sode-gridpanel__scroll')].map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].join(' '); }).join('|');
	const places = () => btns.map((n) => { const r = n.getBoundingClientRect(); return [r.x, r.y, r.width, r.height].map(Math.round).join(' '); }).join('|');
	const box = (n) => { const r = document.createRange(); r.selectNodeContents(n); return r.getBoundingClientRect(); };
	const bad = [], at = places(), was = cells(), f = foot.getBoundingClientRect();
	const small = parseFloat(getComputedStyle(document.documentElement).fontSize) * 1.5;
	const states = [{ leftMs: 10000 }, { leftMs: 60000, drops: true }, { wait: 'busy' }, { wait: 'staged' }];
	for (const s of states) for (const st of ['', 'Router B is down. Its cells are off until it is back.']) {
		text.textContent = bannerLine(s);
		status.textContent = st;
		status.hidden = !st;
		const says = (st ? 'with a status, ' : '') + text.textContent + ': ';
		const parts = [st && box(status), box(body), ...btns.map((n) => n.getBoundingClientRect())].filter(Boolean);
		parts.forEach((r, i) => {
			if (!r.width || r.left < f.left - 1 || r.right > f.right + 1 || r.top < f.top - 1 || r.bottom > f.bottom + 1) bad.push(says + 'part ' + i + ' is cut: ' + [r.left, r.top, r.right, r.bottom].map(Math.round) + ' in ' + [f.left, f.top, f.right, f.bottom].map(Math.round));
			for (const o of parts.slice(i + 1)) if (r.left < o.right - 1 && o.left < r.right - 1 && r.top < o.bottom - 1 && o.top < r.bottom - 1) bad.push(says + 'part ' + i + ' is under another');
		});
		for (const n of [body, st && status].filter(Boolean)) if (n.scrollWidth > n.clientWidth + 1 || n.scrollHeight > n.clientHeight + 1) bad.push(says + (n.id || 'the banner') + ' does not show all of its text');
		for (const n of btns) if (n.scrollWidth > n.clientWidth + 1 || n.getBoundingClientRect().height < small - 1) bad.push(says + n.id + ' is not its full size');
		if (places() !== at) bad.push(says + 'the buttons moved from ' + at + ' to ' + places());
		if (cells() !== was) bad.push(says + 'the cells moved');
	}
	return bad.join('\n');
})`

func TestChromePanelBannerFitsPhone(t *testing.T) {
	b := startBrowser(t)
	b.patience = 30 * time.Second
	a := simApp(t, startSim(t))
	srv := seamServer(t, a)
	ana := userKey(t, a, "Ana")
	waitNamesAndTally(t, a, ana)
	body := func(name string) string {
		return fmt.Sprintf(`{"name":%q,"rows":2,"cols":3,"cells":[{"r":1,"c":1,"kind":"destination","n":%d},{"r":1,"c":2,"kind":"source","n":%d},{"r":2,"c":1,"kind":"clear"},{"r":2,"c":2,"kind":"take"}],"settings":{"mode":"take","askInstanceName":false}}`, name, simDst, simSrc)
	}
	signed := false
	for _, v := range []struct {
		w, h                 int
		scale, density, hash string
	}{{320, 568, "150", "1", ""}, {320, 568, "100", "2", ""}, {390, 844, "130", "3", ""}, {375, 812, "100", "1", ""}, {390, 844, "100", "3", ""}, {320, 568, "150", "1", "#kiosk=1"}} {
		t.Run(fmt.Sprintf("%dx%d at Scale %s Density %s%s", v.w, v.h, v.scale, v.density, v.hash), func(sub *testing.T) {
			b.t = sub
			defer func() { b.t = t }()
			id := makePanel(t, a, ana, body("Before"))
			b.phoneSize(v.w, v.h)
			b.open(srv.URL + "/panels/" + id + v.hash)
			if !signed {
				signInOnPad(b)
				signed = true
			}
			b.waitFor("the panel", `document.querySelector('.sode-panel__cell--destination')?.textContent.includes('DSM1') && !document.documentElement.dataset.sodeLock && document.documentElement.dataset.layout === 'phone' && document.fonts.status === 'loaded'`)
			b.eval(`import('/device.js').then((m) => { m.setPref('scale', '` + v.scale + `'); m.setPref('density', ` + v.density + `); return new Promise((r) => setTimeout(() => r(true), 400)); })`)
			before := b.eval(panelBoxes)
			if rec := apiSend(a, "PUT", "/api/v1/panels/"+id, ana, body("After")); rec.Code != 200 {
				sub.Fatalf("save: %d %s", rec.Code, rec.Body.String())
			}
			b.waitFor("the banner", `!document.getElementById('panel-update').hidden`)
			if now := b.eval(panelBoxes); now != before {
				sub.Errorf("the banner moved the cells\nwas %v\nnow %v", before, now)
			}
			if bad := b.eval(footFits).(string); bad != "" {
				sub.Error(bad)
			}
			b.shot("status-and-banner")
		})
	}
	b.check()
}
