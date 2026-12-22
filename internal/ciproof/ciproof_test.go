package ciproof

import "testing"

// Deliberately failing test: proves a red `ci` blocks the merge. Do not merge.
func TestDeliberateFailure(t *testing.T) { t.Fatal("deliberate failure to prove required check") }
