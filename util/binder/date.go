package binder

import (
	"time"

	opt "github.com/zakiverse/zakiverse-api/util/optional"
)

// DateOpt converts a bound `YYYY-MM-DD` string option into a time option,
// preserving all three states: absent stays absent, explicit null stays null,
// and a value is parsed as a UTC date.
//
// The `date` validator tag has already guaranteed the format by the time this
// runs, so an unparseable value would be a bug rather than user input — it is
// reported as absent (keep the current value) rather than silently writing a
// zero date. Same reasoning as UUIDSlice trusting validation and using MustParse.
func DateOpt(o opt.Optional[*string]) opt.Optional[*time.Time] {
	if !opt.IsDefined(o) {
		return opt.Undefined[*time.Time]()
	}
	if o.V == nil {
		return opt.Defined[*time.Time](nil)
	}
	parsed, err := time.Parse(time.DateOnly, *o.V)
	if err != nil {
		return opt.Undefined[*time.Time]()
	}
	return opt.Defined(&parsed)
}

// Date is the two-state counterpart of DateOpt, for creates rather than patches:
// a bound `YYYY-MM-DD` string becomes a UTC date, and nil stays nil. Unparseable
// input reports nil for the same reason DateOpt reports absent.
func Date(s *string) *time.Time {
	if s == nil {
		return nil
	}
	parsed, err := time.Parse(time.DateOnly, *s)
	if err != nil {
		return nil
	}
	return &parsed
}

// BirthDate parses a birthdate that is either `YYYY-MM-DD` or a year alone
// (`YYYY`). A year alone becomes 31 Dec of it and reports yearOnly, so an exact
// age check on the stored date reads it as "this old by the end of that year".
func BirthDate(s *string) (date *time.Time, yearOnly bool) {
	if s == nil {
		return nil, false
	}
	if len(*s) == 4 {
		parsed, err := time.Parse("2006", *s)
		if err != nil {
			return nil, false
		}
		end := parsed.AddDate(1, 0, -1)
		return &end, true
	}
	return Date(s), false
}

// BirthDateOpt is BirthDate for patches: absent keeps both columns, null clears
// the date and the year-only flag, a value sets both.
func BirthDateOpt(o opt.Optional[*string]) (opt.Optional[*time.Time], opt.Optional[bool]) {
	if !opt.IsDefined(o) {
		return opt.Undefined[*time.Time](), opt.Undefined[bool]()
	}
	date, yearOnly := BirthDate(o.V)
	if o.V != nil && date == nil {
		return opt.Undefined[*time.Time](), opt.Undefined[bool]()
	}
	return opt.Defined(date), opt.Defined(yearOnly)
}
