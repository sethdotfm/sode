package app

import (
	"encoding/json"
	"strconv"
	"time"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// Server -> browser messages. t names the kind (web/core.js switches on it); keys and
// omitempty are what the browser reads: change with web/.

// routeChange is [dst, level, src] on the wire; src is the protecting device for protect
// (-1 = none).
type routeChange struct {
	Dst, Level, Src int
}

// A hello carries one per destination and level (12750 on a 2500 by 750 router), so no reflection.
func (c routeChange) MarshalJSON() ([]byte, error) {
	b := make([]byte, 0, 20)
	b = append(b, '[')
	b = strconv.AppendInt(b, int64(c.Dst), 10)
	b = append(b, ',')
	b = strconv.AppendInt(b, int64(c.Level), 10)
	b = append(b, ',')
	b = strconv.AppendInt(b, int64(c.Src), 10)
	return append(b, ']'), nil
}

func (c *routeChange) UnmarshalJSON(b []byte) error {
	var a [3]int
	if err := json.Unmarshal(b, &a); err != nil {
		return err
	}
	*c = routeChange{a[0], a[1], a[2]}
	return nil
}

type deltaMsg struct {
	T string        `json:"t"`
	U []routeChange `json:"u"`
	// RouterUID: the router of the change, so the page keeps the tally of each router apart.
	RouterUID string `json:"routerUid,omitempty"`
	// from: the router unit of a tally change. The API stream sends it only to the streams of that router. nil is
	// every stream.
	from *routerUnit
}

// helloMsg: every key always sent (none omitempty).
type helloMsg struct {
	T             string           `json:"t"` // "hello"
	Recent        []logstore.Entry `json:"history"`
	More          bool             `json:"more"`
	LevelDefaults []string         `json:"levelDefaults"`
	Cfg           config.Config    `json:"cfg"`
	// Versions: each one Save field's version (onesave.go); a save sends back the one it loaded.
	Versions map[string]string `json:"versions"`
	// Users: the sign-in list. It reaches locked pages, so it holds each name and PIN length (0 for
	// none) and never more; cfg.users stays empty.
	Users      []helloUser `json:"users"`
	ConfigPath string      `json:"configPath"`
	Version    string      `json:"version"`
	// InstallUID: pages compare it with an Item link's install. Never shown.
	InstallUID string `json:"installUid"`
	// NoAdministrator: users and no Administrator (a hand-edited file). The page shows the
	// recovery banner. Only a restart can change it.
	NoAdministrator bool `json:"noAdministrator,omitempty"`
	// NotSaved: env-only mode (no SODE_CONFIG). The page shows the Not saved banner.
	NotSaved bool `json:"notSaved,omitempty"`
	// HistoryUnsaved: the History file does not take entries now (tellUnsaved).
	HistoryUnsaved *historyUnsaved `json:"historyUnsaved,omitempty"`
	// LogUnsaved: the Communication Log does not take rows now (logWriter).
	LogUnsaved *logUnsaved `json:"logUnsaved,omitempty"`
	// BackupFailed: the last scheduled backup was not made. The status shows it to an Administrator.
	BackupFailed *backupFailed `json:"backupFailed,omitempty"`
	// Setup opens the setup wizard (setup.go): only while setup is pending.
	Setup *setupHello `json:"setup,omitempty"`
	// Routers: every router, the first one first (the default router). The page reads the settings, names, tally,
	// levels, link and Protects of each router only from this list.
	Routers []helloRouter `json:"routers"`
}

// helloRouter is one router of the hello. UID is the router's UID in the settings, which is also its unit's UID
// (renameFirstMu). Browsers write it into This browser presets and filter sets. The tally, names and status messages,
// the uptime reply, the Communication Log rows and a take's route name it too. A page takes an unknown UID as the
// first router.
type helloRouter struct {
	UID    string `json:"uid"`
	Prefix string `json:"prefix"`
	Title  string `json:"title"`
	// The settings of the router, each by the JSON name of its `router/<uid>/<attribute>` key. Levels is the level list;
	// its length is the levels setting.
	Address            string          `json:"address"`
	Matrix             int             `json:"matrix"`
	NumberOffset       int             `json:"numberOffset"`
	Levels             []config.Level  `json:"levels"`
	LevelWireOffset    int             `json:"levelWireOffset"`
	LevelNumbering     string          `json:"levelNumbering"`
	DefaultLevels      string          `json:"defaultLevels"`
	NameRereadSeconds  int             `json:"nameRereadSeconds"`
	NameLength         int             `json:"nameLength"`
	NameRequests       string          `json:"nameRequests"`
	TallyResyncSeconds int             `json:"tallyResyncSeconds"`
	FireMode           string          `json:"fireMode"`
	SalvoGroup         int             `json:"salvoGroup"`
	Srcs               [][2]any        `json:"srcs"`
	Dsts               [][2]any        `json:"dsts"`
	At                 time.Time       `json:"at"`
	SavedAt            time.Time       `json:"savedAt,omitzero"` // the names are the saved names table from then; zero after the first read
	Tally              json.RawMessage `json:"tally"`            // routeTriples
	Status             statusMsg       `json:"status"`
	// Via: the rows of the tally whose source a tie line feeds, with their Via (pagevia.go). A `viaRows` message
	// replaces them.
	Via []apiRouteRow `json:"via"`
	// Protected and ProtectBy are the holds and Sode's record of the router (protectRows, protectByListOf).
	Protected json.RawMessage `json:"protected"`
	ProtectBy []protectBy     `json:"protectBy"`
	// ProtectDevice is Sode's device number on this router (0: Protect is off), so the page offers Protect there.
	ProtectDevice int `json:"protectDevice"`
	// ProtectAt: while the link is not up, when it went down, so the page can say how old its Protect rows are. Zero
	// while up, or when the link was never up in this run.
	ProtectAt time.Time `json:"protectAt,omitzero"`
}

type helloUser struct {
	Name string `json:"name"`
	Len  int    `json:"len"`
}

type namesCheckedMsg struct {
	T         string    `json:"t"` // "namesChecked"
	At        time.Time `json:"at"`
	RouterUID string    `json:"routerUid,omitempty"` // as on deltaMsg
}

type namesMsg struct {
	T         string      `json:"t"` // "names"
	Srcs      [][2]any    `json:"srcs"`
	Dsts      [][2]any    `json:"dsts"`
	At        time.Time   `json:"at"`
	RouterUID string      `json:"routerUid,omitempty"` // as on deltaMsg
	from      *routerUnit // as on deltaMsg
}

type filterSetsMsg struct {
	T    string             `json:"t"` // "filterSets"
	Sets []config.FilterSet `json:"sets"`
}

type presetsMsg struct {
	T       string          `json:"t"` // "presets"
	Presets []config.Preset `json:"presets"`
}

type simpleMsg struct {
	T string `json:"t"`
}

// routeResult: Entry is a pointer (entry 0 is real); none for a take never recorded.
type routeResult struct {
	T       string `json:"t"` // "takeResult"
	ID      int    `json:"id"`
	OK      bool   `json:"ok"`
	Err     string `json:"err,omitempty"`
	Already []int  `json:"already,omitempty"`
	Entry   *int   `json:"entry,omitempty"`
}

// historyUnsaved: N entries are only in memory, and Err is why. N is 0 when the file has every entry.
type historyUnsaved struct {
	N   int    `json:"n"`
	Err string `json:"err,omitempty"`
}

// logUnsaved: N rows wait in memory and Lost rows are gone since the start. Err is why, and it is "" while the disk works.
type logUnsaved struct {
	N    int    `json:"n"`
	Lost int64  `json:"lost"`
	Err  string `json:"err,omitempty"`
}

type logUnsavedMsg struct {
	T string `json:"t"` // "logUnsaved"
	logUnsaved
}

type backupFailed struct {
	At  int64  `json:"at"` // Unix ms
	Why string `json:"why"`
}

// backupStatusMsg goes out after each scheduled backup. No Failed: it is good.
type backupStatusMsg struct {
	T      string        `json:"t"` // "backupStatus"
	Failed *backupFailed `json:"failed,omitempty"`
}

type historyUnsavedMsg struct {
	T string `json:"t"` // "historyUnsaved"
	historyUnsaved
}

type recentMsg struct {
	T      string          `json:"t"` // "entry"
	E      *logstore.Entry `json:"e"`
	Update bool            `json:"update,omitempty"`
}

type historyMsg struct {
	T       string           `json:"t"` // "history"
	Before  int              `json:"before"`
	Entries []logstore.Entry `json:"entries"`
	More    bool             `json:"more"`
}

type opResult struct {
	T   string `json:"t"`
	OK  bool   `json:"ok"`
	ID  *int   `json:"id,omitempty"`
	Err string `json:"err,omitempty"`
	// Recheck: refused for want of a PIN recheck; the page asks for it and sends again.
	Recheck bool `json:"recheck,omitempty"`
	// Approval: the Approval itself was refused; the page shows why in its Approval popup.
	Approval bool `json:"approval,omitempty"`
}

type sentAddMsg struct {
	T       string          `json:"t"` // "logAdd"
	Entries []logstore.Sent `json:"entries"`
	Total   int64           `json:"total"`
	Lost    int64           `json:"lost"`
}

type sentPageMsg struct {
	T       string          `json:"t"` // "logPage"
	Before  int64           `json:"before"`
	Entries []logstore.Sent `json:"entries"`
	More    bool            `json:"more"`
	Total   int64           `json:"total"`
	Lost    int64           `json:"lost"`
}

type uptimeMsg struct {
	T      string                 `json:"t"` // "uptimeResult"
	ID     int                    `json:"id"`
	Router string                 `json:"router,omitempty"` // the router UID of the range
	From   int64                  `json:"from"`
	To     int64                  `json:"to"`
	Slot   int64                  `json:"slot"`
	Now    int64                  `json:"now"`
	Start  string                 `json:"start"` // the state at from; "" = nothing recorded
	Trans  []logstore.UptimeTrans `json:"trans"`
	Counts []logstore.UptimeSlot  `json:"counts"`
}
