package random

import (
	"slices"
	"sync"
	"testing"
)

func TestIntNIsEven(t *testing.T) {
	const rolls, sides = 60000, 6
	var counts [sides]int
	for range rolls {
		counts[IntN(sides)]++
	}
	for side, count := range counts {
		if count < 9500 || count > 10500 {
			t.Errorf("%d came %d times, want about %d", side, count, rolls/sides)
		}
	}
}

func TestEverybodyAtOnce(t *testing.T) {
	var group sync.WaitGroup
	for range 20 {
		group.Go(func() {
			for range 1000 {
				if f := Float64(); f < 0 || f >= 1 {
					t.Errorf("got %f", f)
				}
			}
		})
	}
	group.Wait()
}

func TestPermHasEveryNumber(t *testing.T) {
	got := Perm(10)
	slices.Sort(got)
	if !slices.Equal(got, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}) {
		t.Fatalf("got %v", got)
	}
}
