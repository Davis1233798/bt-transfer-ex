package core

type JobState string

const (
	Queued    JobState = "queued"
	Running   JobState = "running"
	Completed JobState = "completed"
	Cancelled JobState = "cancelled"
)

func CanTransition(from, to JobState) bool {
	return (from == Queued && (to == Running || to == Cancelled)) ||
		(from == Running && (to == Completed || to == Cancelled))
}
