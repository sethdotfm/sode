package app

import (
	"crypto/subtle"
	"errors"
	"log"
	"maps"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
	"github.com/sethdotfm/sode/internal/logstore"
)

// With a config path and no users, Sode admits only the setup messages until Finish, and writes nothing to disk
// before it (docs/agents/users-locks.md).

//lint:ignore ST1005 the page shows it as is
var errSetup = errors.New("Sode is not set up yet")

//lint:ignore ST1005 the page shows it as is
var errSetUpDone = errors.New("Sode is already set up")

func (a *App) setupPendingCfg(cfg config.Config) bool {
	return a.cfgPath != "" && len(cfg.Users) == 0
}

func (a *App) setupPending() bool { return a.setupPendingCfg(a.r().cfg) }

// setupRows: each preset's Yes or No for the rows of the Access step. The page holds the words.
func setupRows(v config.AccessValues) map[string]bool {
	return map[string]bool{
		"takeNoSignIn":   !v.Locks.Main,
		"sharedNoSignIn": v.GuestRole == config.RoleTrusted,
		"panelLinks":     v.PublicPanels,
		"appsRead":       v.KeylessAPI && slices.Contains(v.KeylessScopes, config.ScopeNames),
		"appsTake":       v.KeylessAPI && slices.Contains(v.KeylessScopes, config.ScopeTake),
		"pinWaits":       v.PinWaits,
		"tieNoSignIn":    !v.Locks.Main && v.GuestTieLines,
	}
}

type setupPresetView struct {
	Key  string          `json:"key"`
	Name string          `json:"name"`
	Rows map[string]bool `json:"rows"`
}

// setupHello rides the hello only while setup is pending. Preset is SODE_ACCESS_PRESET's key on
// first start, else Standard access. Env: setupEnv, for the "Filled from" hints.
type setupHello struct {
	Preset  string            `json:"preset"`
	Presets []setupPresetView `json:"presets"`
	Env     map[string]string `json:"env,omitempty"`
	// Code: Sode has a setup code, so the page asks for it before it claims setup. Never the code.
	Code bool `json:"code,omitempty"`
	// Shut: setupShut. The page says what to do, and no browser runs setup.
	Shut bool `json:"shut,omitempty"`
}

func (a *App) setupHelloFor(cfg config.Config) *setupHello {
	if !a.setupPendingCfg(cfg) {
		return nil
	}
	h := &setupHello{Preset: "standard", Env: a.setupEnv(), Code: a.setupCode != "", Shut: a.setupShut()}
	if p, _ := config.AccessPresetFromEnv(); p != nil && h.Env["preset"] != "" {
		h.Preset = p.Key
	}
	for _, p := range config.AccessPresets {
		h.Presets = append(h.Presets, setupPresetView{p.Key, p.Name, setupRows(p.Values)})
	}
	return h
}

// setupReq: the wizard's answers, sent one time at Finish.
type setupReq struct {
	Name           string `json:"name"`
	Pin            string `json:"pin"`
	Title          string `json:"title"` // the Router title
	Router         string `json:"router"`
	Levels         int    `json:"levels"`
	LevelNumbering string `json:"levelNumbering"`
	NumberOffset   int    `json:"numberOffset"`
	FireMode       string `json:"fireMode"`
	SalvoGroup     int    `json:"group"`
	ProtectDevice  int    `json:"protectDevice"` // Sode's device number; the wizard starts it as the group
	Preset         string `json:"preset"`
}

// setupKeys: the one Save keys Finish writes, for the Settings saves row. setupRouterAttrs are the default router's
// (router/<uid>/<attribute>).
var setupKeys = []string{"locks", "autoLockMinutes", "guestRole", "pinWaits", "publicPanels",
	"api", "guestApiScopes", "newPanelActs", "newUserDefaults"}

var setupRouterAttrs = []string{"title", "address", "levels", "levelNumbering", "numberOffset", "fireMode", "salvoGroup", "protectDevice"}

// setupHold: the one browser that runs setup. addr is the address before its Router step moved
// the link. Sode puts it back when that browser closes or loses control, since its answers go.
type setupHold struct {
	owner *client
	addr  string
	moved bool
	key   string // for POST /api/setup/restore (setuprestore.go); a new owner gets a new one
}

var errSetupElsewhere = errors.New("another browser runs setup now: take control to run it here")

// setupCodeErr: the setup code is missing or wrong, so the page asks for it again (setupClaimResult code).
type setupCodeErr struct{ msg string }

func (e setupCodeErr) Error() string { return e.msg }

var errSetupCode = setupCodeErr{"Sode was started with a setup code: enter it to run setup"}

// SetSetupCode: SODE_SETUP_CODE or -setup-code. Call it before Run. Empty leaves setup open to the first browser.
func (a *App) SetSetupCode(code string) { a.setupCode = strings.TrimSpace(code) }

//lint:ignore ST1005 the page shows it as is
var errSetupShut = errors.New("Sode was set up before, and its settings are gone. Setup stays shut until the settings are back, or until Sode starts with a setup code")

// earlierInstall tells what shows that this install was set up before, or "". An External change is no sign: the
// Router step moves the live link, so History can have some before Finish.
func earlierInstall(cfgPath string, hist *logstore.History) string {
	if config.PrevHasUsers(cfgPath) {
		return "config.yaml.prev has users"
	}
	if hist != nil {
		es, _ := hist.Page(-1, historyMax)
		if slices.ContainsFunc(es, func(e logstore.Entry) bool { return !e.Ext }) {
			return "History has takes"
		}
	}
	return ""
}

// setupShut: a lost or damaged config.yaml must not give the install to the first browser. A setup code proves the person.
func (a *App) setupShut() bool { return a.setupSeen != "" && a.setupCode == "" }

// setupSeenProblem is for the process log and the start row. "" when this is a new install or Sode is set up.
func (a *App) setupSeenProblem() string {
	if a.setupSeen == "" || !a.setupPending() {
		return ""
	}
	p := "config.yaml has no users, but Sode was set up before: " + a.setupSeen
	if a.setupShut() {
		p += ". Setup is shut. Stop Sode and put config.yaml.prev or another good copy in the place of config.yaml. To restore a backup or to set up Sode again, set SODE_SETUP_CODE"
	}
	return p
}

// setupProveLocked: with a setup code, a connection runs setup only after it sends the code one time. Wrong codes
// wait as wrong PINs do, so the code cannot be guessed at socket speed. Caller holds cfgMu.
func (a *App) setupProveLocked(c *client, code string) error {
	if a.setupShut() {
		return errSetupShut
	}
	if a.setupCode == "" || c.setupProved {
		return nil
	}
	if code == "" {
		return errSetupCode
	}
	if err := a.tryPin(a.setupCodes, c.ip, func() bool {
		return subtle.ConstantTimeCompare([]byte(code), []byte(a.setupCode)) == 1
	}); err != nil {
		return setupCodeErr{strings.ReplaceAll(err.Error(), "PIN", "setup code")}
	}
	c.setupProved = true
	return nil
}

// setupMayLocked: nil when c runs setup. Caller holds cfgMu.
func (a *App) setupMayLocked(c *client) error {
	if a.setupShut() {
		return errSetupShut
	}
	if a.setupCode != "" && !c.setupProved {
		return errSetupCode
	}
	if !a.setupOwnsLocked(c) {
		return errSetupElsewhere
	}
	return nil
}

// setupOwnsLocked: the first browser to claim or act runs setup. Caller holds cfgMu.
func (a *App) setupOwnsLocked(c *client) bool {
	if a.setup.owner == nil {
		a.setup.owner = c
	}
	return a.setup.owner == c
}

// Caller holds cfgMu.
func (a *App) setupDropLocked() {
	if !a.setup.moved {
		return
	}
	addr := a.setup.addr
	a.setup.moved = false
	if err := a.commit(func(cfg *config.Config) error {
		cfg.EditDefaultRouter().Address = addr
		return nil
	}, commitOpts{noWrite: true}); err != nil {
		log.Printf("setup: put back the router address: %v", err)
	}
}

// setupClaim: the page asks to run setup. take is Take control: the browser that ran it is told
// and its answers are dropped. A phone never sends it (web/setupwizard.js).
func (a *App) setupClaim(c *client, take bool, code string) error {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if !a.setupPending() {
		return errSetUpDone
	}
	if err := a.setupProveLocked(c, code); err != nil {
		return err
	}
	was := a.setup.owner
	if a.setupOwnsLocked(c) {
		return nil
	}
	if !take {
		return errSetupElsewhere
	}
	a.setup.owner, a.setup.key = c, ""
	a.restoring.Swap(nil).end()
	a.setupDropLocked()
	a.reply(was, struct {
		T string `json:"t"`
	}{"setupTaken"})
	log.Printf("setup: %s took control from %s", c.ip, was.ip)
	return nil
}

func (a *App) setupLeft(c *client) {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if a.setup.owner != c {
		return
	}
	a.setup.owner, a.setup.key = nil, ""
	a.restoring.Swap(nil).end()
	if !a.setupPending() {
		return
	}
	a.setupDropLocked()
	free := []byte(`{"t":"setupFree"}`)
	a.mu.Lock()
	for cl := range a.clients {
		a.deliver(cl, free)
	}
	a.mu.Unlock()
}

// setupRouter moves the live link to the address from the Router step and does not save.
// The page can then say if the router answers.
func (a *App) setupRouter(c *client, addr string) error {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if !a.setupPending() {
		return errSetUpDone
	}
	if err := a.setupMayLocked(c); err != nil {
		return err
	}
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return errors.New("enter the router's address")
	}
	was := a.r().cfg.DefaultRouter().Address
	err := a.commit(func(c *config.Config) error {
		c.EditDefaultRouter().Address = addr
		return nil
	}, commitOpts{noWrite: true})
	if err == nil && !a.setup.moved {
		a.setup.addr, a.setup.moved = was, true
	}
	return err
}

const setupAddKey = "user/new:0/add"

func (a *App) setupFinish(c *client, s setupReq) (config.User, error) {
	a.cfgMu.Lock()
	defer a.cfgMu.Unlock()
	if !a.setupPending() {
		//lint:ignore ST1005 the page shows it as is
		return config.User{}, errors.New("Sode is already set up: sign in instead")
	}
	if err := a.setupMayLocked(c); err != nil {
		return config.User{}, err
	}
	preset, err := config.AccessPresetByName(s.Preset)
	if err != nil {
		return config.User{}, err
	}
	name := strings.TrimSpace(s.Name)
	if err := userNameRefusal(name); err != nil {
		return config.User{}, err
	}
	if strings.TrimSpace(s.Router) == "" {
		return config.User{}, errors.New("enter the router's address")
	}
	was := a.r().cfg
	if err := config.CheckUserPinRules(s.Pin, was.MaxPinLen); err != nil {
		return config.User{}, err
	}
	hash, err := config.HashPin(s.Pin)
	if err != nil {
		return config.User{}, err
	}
	u := config.User{ID: config.NewUserID(), Name: name, Role: config.RoleAdministrator, Pin: hash, Len: len(s.Pin)}
	err = a.commit(func(cfg *config.Config) error {
		// The wizard sets up the default router, the only one while setup is pending.
		r := cfg.EditDefaultRouter()
		r.Title, r.Address = strings.TrimSpace(s.Title), strings.TrimSpace(s.Router)
		if r.Levels != s.Levels {
			r.DefaultLevels = "" // blank: every level of the new count
		}
		r.Levels, r.LevelNumbering, r.NumberOffset = s.Levels, s.LevelNumbering, s.NumberOffset
		r.FireMode, r.SalvoGroup, r.ProtectDevice = s.FireMode, s.SalvoGroup, s.ProtectDevice
		preset.Apply(cfg)
		u.Persistent, u.NoAutoLock = cfg.NewUserDefaults.Persistent, cfg.NewUserDefaults.NoAutoLock
		cfg.Users = []config.User{u}
		return nil
	}, commitOpts{})
	if err != nil {
		return config.User{}, err
	}
	a.setup = setupHold{}
	a.restoring.Swap(nil).end()
	after := a.r().cfg
	a.recordSetup(c, was, after, u.ID)
	first := a.firstUnit()
	a.mu.Lock()
	src, dst := maps.Clone(first.router.srcNames), maps.Clone(first.router.dstNames)
	signed, _ := after.FindUserByID(u.ID)
	c.u.sess = &session{seen: a.now()}
	c.u.recheck = recheck{}
	c.u.user.Store(&signed)
	a.syncAccessMu(c)
	a.mu.Unlock()
	// flush writes no names table while setup is pending.
	if len(src)+len(dst) > 0 {
		a.names.save(after.DefaultRouter().UID, a.now(), src, dst)
	}
	log.Printf("setup: finished, %s is the first Administrator", name)
	return signed, nil
}

func (a *App) recordSetup(c *client, was, now config.Config, id string) {
	var fields []logstore.SavedField
	keys := slices.Clone(setupKeys)
	for _, at := range setupRouterAttrs {
		keys = append(keys, "router/"+now.DefaultRouter().UID+"/"+at)
	}
	for _, key := range keys {
		spec, _ := lookupField(key)
		label := fieldLabels[key]
		if spec.item != "" {
			label = itemLabel(key, was, now)
		}
		f := newSavedField(key, spec.section, label)
		if spec.secret {
			f.Changed = true
		} else {
			f.New = fieldJSON(now, key)
		}
		fields = append(fields, f)
	}
	add := newSavedField(setupAddKey, usersSection, "")
	fields = append(fields, a.addedFields(add, setupAddKey, now, &saveCtx{made: map[string]string{setupAddKey: id}})...)
	actor := connActor(c)
	if u, ok := now.FindUserByID(id); ok {
		actor.Name, actor.User = u.Name, u.ID
	}
	a.recordSave(actor, "setup", fields, len(criticalEdits(was, now, config.User{})) > 0)
}

func (a *App) serveSetupRouter(c *client, m *inMsg) {
	err := a.setupRouter(c, m.Router)
	a.command(c, "setupRouter", outcome(err), "", err)
	a.reply(c, opResultFor("setupRouter", &m.ID, err))
}

func (a *App) serveSetupFinish(c *client, m *inMsg) {
	defer m.finish()
	res := userResult{T: "setupFinishResult", OK: true, ID: m.ID}
	var s setupReq
	if m.Setup != nil {
		s = *m.Setup
	}
	u, err := a.setupFinish(c, s)
	if err != nil {
		res.OK, res.Err = false, err.Error()
		a.command(c, "setupFinish", "refused", "", err)
		a.reply(c, res)
		return
	}
	a.command(c, "setupFinish", "ok", "", nil)
	res.Token = a.issueToken(c, true)
	res.Tab = res.Token != "" && !u.Persistent
	a.mu.Lock()
	a.syncAccessMu(c)
	a.mu.Unlock()
	a.reply(c, res)
}

func (a *App) serveSetupClaim(c *client, m *inMsg) {
	err := a.setupClaim(c, m.TakeOver, m.SetupCode)
	var codeErr setupCodeErr
	switch {
	case errors.As(err, &codeErr) && m.SetupCode != "":
		a.refusedTry(c, c.who(), "setupClaim", "", "setup code", err)
	case m.TakeOver:
		a.command(c, "setupClaim", outcome(err), "take control", err)
	}
	a.reply(c, struct {
		opResult
		Code bool `json:"code,omitempty"` // ask the setup code again
	}{opResultFor("setupClaim", &m.ID, err), errors.As(err, &codeErr)})
}
