package domain

import (
	"regexp"
	"time"

	"github.com/google/uuid"
)

type Submission struct {
	ID          string    `json:"id"`
	Student     string    `json:"student_id"`
	Assignment  string    `json:"assignment_id"`
	Artifact    string    `json:"artifact_id"`
	Filename    string    `json:"filename"`
	SubmittedAt time.Time `json:"submitted_at"`
}

var name = regexp.MustCompile(`^[\pL\pN_-][\pL\pN_.-]{0,63}$`)
var digest = regexp.MustCompile("^[a-f0-9]{64}$")

func (s Submission) Valid() bool {
	return uuid.Validate(s.ID) == nil && len(s.ID) == 36 &&
		name.MatchString(s.Student) && name.MatchString(s.Assignment) &&
		digest.MatchString(s.Artifact) && len(s.Filename) > 0 && len(s.Filename) <= 255
}
