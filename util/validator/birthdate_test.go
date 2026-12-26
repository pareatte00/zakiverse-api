package validator

import "testing"

func TestBirthdateTag(t *testing.T) {
	type req struct {
		D *string `validate:"omitempty,birthdate"`
	}
	for s, want := range map[string]bool{
		"2008": true, "2008-12-31": true, "2008-02-30": false, "08": false, "20081": false, "0999": false,
	} {
		v := s
		if ok, _, _ := Validate(req{&v}); ok != want {
			t.Errorf("%q: valid=%v, want %v", s, ok, want)
		}
	}
}
