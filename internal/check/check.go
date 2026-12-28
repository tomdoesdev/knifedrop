// Package check shares failure reporting between the rules and game tests.
// Keep the failing condition, message and test location together at the call site.
package check

import "testing"

// ErrorIf records an independent mismatch and lets the test check the rest.
func ErrorIf(t testing.TB, failed bool, format string, args ...any) {
	if failed {
		t.Helper()
		t.Errorf(format, args...)
	}
}

// FatalIf stops a test whose remaining steps depend on this condition.
func FatalIf(t testing.TB, failed bool, format string, args ...any) {
	if failed {
		t.Helper()
		t.Fatalf(format, args...)
	}
}

// NoError aborts setup at the original call site.
func NoError(t testing.TB, err error) {
	if err != nil {
		t.Helper()
		t.Fatal(err)
	}
}
