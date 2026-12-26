package binder

import (
	"testing"
	"time"

	opt "github.com/zakiverse/zakiverse-api/util/optional"
)

func TestBirthDate(t *testing.T) {
	str := func(s string) *string { return &s }
	cases := []struct {
		in       *string
		want     string
		yearOnly bool
	}{
		{nil, "", false},
		{str("2008-05-17"), "2008-05-17", false},
		{str("2012"), "2012-12-31", true},
		{str("2000"), "2000-12-31", true},
	}
	for _, c := range cases {
		got, yearOnly := BirthDate(c.in)
		gotStr := ""
		if got != nil {
			gotStr = got.Format(time.DateOnly)
		}
		if gotStr != c.want || yearOnly != c.yearOnly {
			t.Errorf("BirthDate(%v) = %q, %v; want %q, %v", c.in, gotStr, yearOnly, c.want, c.yearOnly)
		}
	}
}

func TestBirthDateOpt(t *testing.T) {
	date, yearOnly := BirthDateOpt(opt.Undefined[*string]())
	if opt.IsDefined(date) || opt.IsDefined(yearOnly) {
		t.Fatal("absent must keep both columns")
	}

	date, yearOnly = BirthDateOpt(opt.Defined[*string](nil))
	if !opt.IsDefined(date) || date.V != nil || !opt.IsDefined(yearOnly) || yearOnly.V {
		t.Fatal("null must clear the date and the flag")
	}

	full := "1999-01-02"
	date, yearOnly = BirthDateOpt(opt.Defined(&full))
	if date.V == nil || date.V.Format(time.DateOnly) != full || !opt.IsDefined(yearOnly) || yearOnly.V {
		t.Fatal("a full date must set the date and clear the flag")
	}

	year := "2010"
	date, yearOnly = BirthDateOpt(opt.Defined(&year))
	if date.V == nil || date.V.Format(time.DateOnly) != "2010-12-31" || !yearOnly.V {
		t.Fatal("a year must store 31 Dec and set the flag")
	}
}
