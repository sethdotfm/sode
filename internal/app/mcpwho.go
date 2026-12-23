package app

import (
	"net/url"
	"slices"
	"strings"

	"github.com/sethdotfm/sode/internal/config"
)

func mcpPass(path string) func(*mcpRun, map[string]any) (any, error) {
	return func(x *mcpRun, _ map[string]any) (any, error) { return x.send("GET", path, nil, nil) }
}

var mcpBasicTools = []mcpTool{
	{
		Name: "sode_whoami", Title: "What this key can do", Annotations: mcpReads,
		Description: "Who you act as, the scopes of this key, and if it can take or protect. When it cannot, the answer gives the reason. " +
			"Use it first when a tool that you need is not in the list.",
		InputSchema: obj(map[string]any{}),
		call:        (*mcpRun).toolWhoami,
	},
	{
		Name: "sode_status", Title: "Link status", scope: config.ScopeStatus, Annotations: mcpReads,
		Description: "Sode's state and the link state of each router.",
		InputSchema: obj(map[string]any{}),
		call:        mcpPass("/status"),
	},
	{
		Name: "sode_routers", Title: "Routers", Annotations: mcpReads,
		Description: "The routers Sode controls, each with its UID, prefix and title. Other tools take the UID as router.",
		InputSchema: obj(map[string]any{}),
		call:        mcpPass("/routers"),
	},
}

// toolWhoami is the one tool that reads the key's own record. It gives only what the user chose for this key.
func (x *mcpRun) toolWhoami(map[string]any) (any, error) {
	list, err := x.routerList()
	if err != nil {
		return nil, err
	}
	live := func(scope string) string {
		switch {
		case x.cl.has(scope):
			return "on"
		case slices.Contains(x.cl.Key.Scopes, scope):
			return "off: Assistant takes is off in Settings > Access > API"
		}
		return "off: this key does not have the " + scope + " scope"
	}
	return map[string]any{
		"user": x.cl.Actor.Name, "key": x.cl.Actor.Key, "scopes": x.cl.Scopes,
		"take": live(config.ScopeTake), "protect": live(config.ScopeProtect),
		"routers": len(list), "answerLimitBytes": mcpAnswerMax,
	}, nil
}

// panelRead gives GET /panels/{ref}, with numbers kept as they were sent, so a merge can put it back.
func (x *mcpRun) panelRead(ref string) (map[string]any, error) {
	b, err := x.send("GET", "/panels/"+url.PathEscape(ref), nil, nil)
	if err != nil {
		if isNotFound(err) {
			return nil, toolRefuse("not_found", "No panel %s that this key can use. Find its id or slug with sode_list_panels.", quote(ref))
		}
		return nil, err
	}
	return decodeNumbers(b)
}

func panelShortName(p map[string]any) string {
	if s, _ := p["slug"].(string); s != "" {
		return s
	}
	s, _ := p["id"].(string)
	return s
}

func (x *mcpRun) toolPanelLink(args map[string]any) (any, error) {
	p, err := x.panelRead(argStr(args, "panel"))
	if err != nil {
		return nil, err
	}
	base := strings.TrimRight(argStr(args, "base"), "/")
	if base == "" {
		base = outerBase(x.r)
	}
	return map[string]any{"link": base + "/panels/" + panelShortName(p), "acts": p["acts"]}, nil
}
