package application

import (
	"context"
	"fmt"
	"time"
)

type Submission struct {
	ID         string    `json:"id"`
	Student    string    `json:"student_id"`
	Assignment string    `json:"assignment_id"`
	Artifact   string    `json:"artifact_id"`
	Filename   string    `json:"filename"`
	Submitted  time.Time `json:"submitted_at"`
}

type Check struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type Report struct {
	ID         string    `json:"submission_id"`
	Assignment string    `json:"assignment_id"`
	Status     string    `json:"status"`
	Success    bool      `json:"success"`
	Checks     []Check   `json:"checks"`
	Created    time.Time `json:"created_at"`
}

type Result struct {
	Submission Submission `json:"submission"`
	Report     *Report    `json:"report"`
	Status     string     `json:"status"`
}

type Summary struct {
	Assignment string   `json:"assignment_id"`
	Passed     int      `json:"passed"`
	Failed     int      `json:"failed"`
	Pending    int      `json:"pending"`
	Items      []Result `json:"items"`
}

type Store interface {
	Save(context.Context, []byte) (string, error)
}

type Registry interface {
	Register(context.Context, Submission) (Submission, error)
	Get(context.Context, string) (Submission, error)
	List(context.Context, string) ([]Submission, error)
}

type Analyzer interface {
	Run(context.Context, Submission) (Report, error)
	Report(context.Context, string) (Report, error)
	Reports(context.Context, string) ([]Report, error)
}

type Service struct {
	Files    Store
	Registry Registry
	Analysis Analyzer
}

func (s Service) Submit(ctx context.Context, in Submission, data []byte) (Result, error) {
	id, err := s.Files.Save(ctx, data)
	if err != nil {
		return Result{}, err
	}
	in.Artifact = id
	saved, err := s.Registry.Register(ctx, in)
	if err != nil {
		return Result{}, err
	}
	return s.analyze(ctx, saved)
}

func (s Service) Retry(ctx context.Context, id string) (Result, error) {
	saved, err := s.Registry.Get(ctx, id)
	if err != nil {
		return Result{}, err
	}
	return s.analyze(ctx, saved)
}

func (s Service) analyze(ctx context.Context, saved Submission) (Result, error) {
	report, err := s.Analysis.Run(ctx, saved)
	if err != nil {
		return Result{Submission: saved}, fmt.Errorf("analysis: %w", err)
	}
	return Result{saved, &report, report.Status}, nil
}

func (s Service) Summary(ctx context.Context, id string) (Summary, error) {
	summary := Summary{Assignment: id, Items: []Result{}}
	items, err := s.Registry.List(ctx, id)
	if err != nil {
		return summary, err
	}
	reports, err := s.Analysis.Reports(ctx, id)
	if err != nil {
		return summary, err
	}
	byID := make(map[string]*Report, len(reports))
	for i := range reports {
		byID[reports[i].ID] = &reports[i]
	}
	for _, item := range items {
		report := byID[item.ID]
		status := "PENDING"
		if report == nil {
			summary.Pending++
		} else {
			status = report.Status
			if report.Success {
				summary.Passed++
			} else {
				summary.Failed++
			}
		}
		summary.Items = append(summary.Items, Result{item, report, status})
	}
	return summary, nil
}
