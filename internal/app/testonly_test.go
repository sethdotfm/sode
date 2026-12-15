package app

import (
	"errors"

	"github.com/sethdotfm/sode/internal/config"
)

// Helpers only tests call.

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
