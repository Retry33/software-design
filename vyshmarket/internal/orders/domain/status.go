package domain

type Status string

const (
	StatusNew       Status = "NEW"
	StatusFinished  Status = "FINISHED"
	StatusCancelled Status = "CANCELLED"
)

func (s Status) valid() bool {
	return s == StatusNew || s == StatusFinished || s == StatusCancelled
}
