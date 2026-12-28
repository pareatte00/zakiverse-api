package mission

const (
	CodeLogin     = "login"
	CodeOpenOne   = "open_1"
	CodeOpenTwo   = "open_2"
	CodeEchoPick  = "echo_pick"
	CodeAllOfThem = "all"
)

type Status struct {
	Code      string
	Goal      int32
	Progress  int32
	Reward    int32
	IsClaimed bool
}

func (s Status) isDone() bool {
	return s.Progress >= s.Goal
}

// buildStatuses lists today's missions. Being here at all is the login one, and
// the last one is for finishing the others.
func buildStatuses(packsOpened, echoesPicked int32, claimed map[string]bool) []Status {
	statuses := []Status{
		{Code: CodeLogin, Goal: 1, Progress: 1, Reward: 10},
		{Code: CodeOpenOne, Goal: 1, Progress: packsOpened, Reward: 20},
		{Code: CodeOpenTwo, Goal: 2, Progress: packsOpened, Reward: 40},
		{Code: CodeEchoPick, Goal: 1, Progress: echoesPicked, Reward: 30},
	}

	var done int32
	for i := range statuses {
		statuses[i].Progress = min(statuses[i].Progress, statuses[i].Goal)
		if statuses[i].isDone() {
			done++
		}
	}
	statuses = append(statuses, Status{Code: CodeAllOfThem, Goal: int32(len(statuses)), Progress: done, Reward: 100})

	for i := range statuses {
		statuses[i].IsClaimed = claimed[statuses[i].Code]
	}
	return statuses
}
