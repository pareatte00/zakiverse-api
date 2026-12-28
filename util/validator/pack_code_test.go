package validator

import "testing"

func TestPackCode(t *testing.T) {
	for code, want := range map[string]bool{"HH-01": true, "ZK-99": true, "hh-01": false, "HH01": false, "HH/01": false, "HHH-01": false, "HH-1": false, "HH-001": false, "HH-01\n": false} {
		if got := validate.Var(code, tagPackCode) == nil; got != want {
			t.Errorf("%q: got %v, want %v", code, got, want)
		}
	}
}
