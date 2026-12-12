package domain

import (
	"strings"
	"testing"

	"github.com/google/uuid"
)

func TestSubmissionValidation(t *testing.T) {
	good := Submission{ID: uuid.NewString(), Student: "Иван_42", Assignment: "ДЗ-3.1", Artifact: strings.Repeat("a", 64), Filename: "работа.zip"}
	if !good.Valid() {
		t.Fatal("valid submission rejected")
	}
	for name, change := range map[string]func(*Submission){
		"invalid id":     func(s *Submission) { s.ID = "bad" },
		"empty student":  func(s *Submission) { s.Student = "" },
		"long student":   func(s *Submission) { s.Student = strings.Repeat("Я", 65) },
		"dot prefix":     func(s *Submission) { s.Assignment = ".hidden" },
		"path separator": func(s *Submission) { s.Assignment = "a/b" },
		"short hash":     func(s *Submission) { s.Artifact = "ab" },
		"non hex":        func(s *Submission) { s.Artifact = strings.Repeat("g", 64) },
		"missing name":   func(s *Submission) { s.Filename = "" },
		"long name":      func(s *Submission) { s.Filename = strings.Repeat("a", 256) },
	} {
		t.Run(name, func(t *testing.T) {
			in := good
			change(&in)
			if in.Valid() {
				t.Fatal("invalid input accepted")
			}
		})
	}
}
