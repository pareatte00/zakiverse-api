// Package random draws everything that is left to chance in the game from the
// secure source of the system, so no result can be worked out from earlier ones.
package random

import (
	"crypto/rand"
	"encoding/binary"
	mathrand "math/rand/v2"
)

type secureSource struct{}

func (secureSource) Uint64() uint64 {
	var b [8]byte
	// It never fails: without randomness the program stops.
	_, _ = rand.Read(b[:])
	return binary.NativeEndian.Uint64(b[:])
}

// source keeps nothing between draws, so everybody can use it at the same time.
var source = mathrand.New(secureSource{})

// Float64 is at least 0 and less than 1.
func Float64() float64 { return source.Float64() }

// IntN is at least 0 and less than n.
func IntN(n int) int { return source.IntN(n) }

// Perm returns the numbers from 0 up to n in random order.
func Perm(n int) []int { return source.Perm(n) }

func Shuffle(n int, swap func(i, j int)) { source.Shuffle(n, swap) }
