// Package activity tells if the API was used since somebody last looked.
package activity

import "sync/atomic"

type Tracker struct {
	used atomic.Bool
}

// New starts as used, so the first look always finds something to do.
func New() *Tracker {
	t := &Tracker{}
	t.Mark()
	return t
}

func (t *Tracker) Mark() { t.used.Store(true) }

// Take reports whether there was a Mark since the last Take.
func (t *Tracker) Take() bool { return t.used.Swap(false) }
