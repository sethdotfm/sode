package app

import (
	"strings"
	"unicode"

	"github.com/sethdotfm/sode/internal/config"
)

// A fired preset is an ordinary take and needs no PIN.
func (a *App) SavePresets(c *client, presets []config.Preset) error {
	return a.saveList(c, func(cur *config.Config) error {
		was := cur.Presets
		cur.Presets = a.namePresets(*cur, cur.DefaultRouter().UID, config.WithPresetExtras(presets, cur.Presets))
		cur.Bookmarks = config.RenamedPresetBookmarks(cur.Bookmarks, "global", was, cur.Presets)
		cur.PresetKeysAfterEveryoneSave(was, c.userID())
		return nil
	})
}

// SavePresetKeys saves Everyone's key map (GLOSSARY.md, Preset key) for a Trusted user or an Administrator. A
// user's Me map rides profileSave. config.Validate refuses a bad one (PresetKeysProblem).
func (a *App) SavePresetKeys(c *client, list []config.PresetKey) error {
	if list == nil {
		list = []config.PresetKey{}
	}
	return a.saveList(c, func(cur *config.Config) error {
		cur.PresetKeys = config.ClonePresetKeys(list)
		return nil
	})
}

type presetKeysMsg struct {
	T          string             `json:"t"` // "presetKeys"
	PresetKeys []config.PresetKey `json:"presetKeys"`
}

// The file keeps the save-time name for import and Broken checks; a number with no router name keeps its stored name.
// A blank router is routerUIDOf's answer for the request: with two or more routers it stays blank, and requestRouters
// refuses the save. cfg is the settings of the save: before renameFirstMu, its first router's UID is the first unit. A
// router with no unit changes nothing.
func (a *App) namePresets(cfg config.Config, uid string, ps []config.Preset) []config.Preset {
	u, ok := a.unitOfRouter(cfg, uid)
	if !ok {
		return ps
	}
	blank, _ := routerUIDOf(cfg, "")
	a.mu.Lock()
	defer a.mu.Unlock()
	w := config.RefWalk{Fn: func(kind string, f config.Ref) []config.Ref {
		n := sideNames(kind, u.router.srcNames, u.router.dstNames)[f.N]
		if f.Router == "" {
			f.Router = blank
		}
		if f.Router != uid || strings.TrimSpace(n) == "" {
			return nil
		}
		f.Name = n
		return []config.Ref{f}
	}}
	for i := range ps {
		w.Preset(&ps[i])
	}
	return ps
}

// cleanPresetName: safe to log (no control characters, trimmed, 32 runes). Not matched
// against cfg.Presets: a browser's own presets exist only there.
func cleanPresetName(s string) string { return cleanText(s, 32) }

func cleanText(s string, max int) string {
	r := make([]rune, 0, max)
	for _, c := range s {
		if !unicode.IsPrint(c) {
			continue
		}
		r = append(r, c)
		if len(r) == max {
			break
		}
	}
	return strings.TrimSpace(string(r))
}
