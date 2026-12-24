// Package stress holds the stress test (stress_test.go): many people and agents on one Sode with two simulated
// routers. It has no code that Sode uses. docs/research/stress-2026-12-24.md has the method and the measured numbers.
//
//	SODE_STRESS=quick go test ./internal/stress -run '^TestStress$' -v -count=1
package stress
