package clients

import (
	"bytes"
	"context"

	"vyshbuild/internal/remote"
	"vyshbuild/services/gateway/internal/application"
)

type Store struct{ Client remote.Client }
type Registry struct{ Client remote.Client }
type Analysis struct{ Client remote.Client }

func (s Store) Save(ctx context.Context, data []byte) (string, error) {
	var result struct {
		ID string `json:"id"`
	}
	err := s.Client.Do(ctx, "POST", "/artifacts", bytes.NewReader(data), &result)
	return result.ID, err
}

func (s Registry) Register(ctx context.Context, in application.Submission) (application.Submission, error) {
	var out application.Submission
	err := s.Client.Post(ctx, "/submissions", in, &out)
	return out, err
}

func (s Registry) Get(ctx context.Context, id string) (application.Submission, error) {
	var out application.Submission
	err := s.Client.Do(ctx, "GET", "/submissions/"+id, nil, &out)
	return out, err
}

func (s Registry) List(ctx context.Context, id string) ([]application.Submission, error) {
	var out []application.Submission
	err := s.Client.Do(ctx, "GET", "/assignments/"+id+"/submissions", nil, &out)
	return out, err
}

func (s Analysis) Run(ctx context.Context, in application.Submission) (application.Report, error) {
	var out application.Report
	err := s.Client.Post(ctx, "/reports", in, &out)
	return out, err
}

func (s Analysis) Report(ctx context.Context, id string) (application.Report, error) {
	var out application.Report
	err := s.Client.Do(ctx, "GET", "/reports/"+id, nil, &out)
	return out, err
}

func (s Analysis) Reports(ctx context.Context, id string) ([]application.Report, error) {
	var out []application.Report
	err := s.Client.Do(ctx, "GET", "/assignments/"+id+"/reports", nil, &out)
	return out, err
}
