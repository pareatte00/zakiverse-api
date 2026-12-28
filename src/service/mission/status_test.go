package mission

import "testing"

func TestBuildStatuses(t *testing.T) {
	progress := func(statuses []Status) (out [5]int32) {
		for i, status := range statuses {
			out[i] = status.Progress
		}
		return out
	}

	if got := progress(buildStatuses(0, 0, nil)); got != [5]int32{1, 0, 0, 0, 1} {
		t.Errorf("a new day: %v", got)
	}
	if got := progress(buildStatuses(1, 0, nil)); got != [5]int32{1, 1, 1, 0, 2} {
		t.Errorf("one pack: %v", got)
	}

	// Finishing the four pays for one normal pack, and the bonus for another.
	var coins int32
	for _, status := range buildStatuses(0, 0, nil) {
		coins += status.Reward
	}
	if coins != 200 {
		t.Errorf("a whole day pays %d", coins)
	}

	statuses := buildStatuses(10, 1, map[string]bool{CodeOpenOne: true})
	if got := progress(statuses); got != [5]int32{1, 1, 2, 1, 4} {
		t.Errorf("everything: %v", got)
	}
	for _, status := range statuses {
		if !status.isDone() || status.IsClaimed != (status.Code == CodeOpenOne) {
			t.Errorf("everything: %+v", status)
		}
	}
}
