package app

import (
	"errors"

	"github.com/sethdotfm/sode/internal/config"
)

// Helpers only tests call.

// update: a commit with no effects past the swap and the token steps, in the order commit
// runs them. Caller holds cfgMu.
func (a *App) update(mutate func(*config.Config) error) error {
	old, nr, err := a.updateWith(mutate, true)
	if err != nil {
		return err
	}
	a.mu.Lock()
	promoted := a.swapMu(old, nr)
	a.mu.Unlock()
	a.settleTokens(nr.cfg, promoted)
	return nil
}

func isRoleErr(err error) bool {
	var r roleErr
	return errors.As(err, &r)
}

func fixedNs(v any) []int {
	l, _ := v.([]config.Ref)
	out := make([]int, len(l))
	for i, f := range l {
		out[i] = f.N
	}
	return out
}
