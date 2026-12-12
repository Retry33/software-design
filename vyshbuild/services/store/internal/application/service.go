package application

import (
	"context"

	"vyshbuild/services/store/internal/domain"
)

type Files interface {
	Put(string, []byte) error
	Read(string) ([]byte, error)
}

type Catalog interface {
	Register(context.Context, domain.Artifact) error
	Exists(context.Context, string) (bool, error)
}

type Service struct {
	Files   Files
	Catalog Catalog
}

func (s Service) Save(ctx context.Context, data []byte) (domain.Artifact, error) {
	a := domain.Identify(data)
	if err := s.Files.Put(a.ID, data); err != nil {
		return a, err
	}
	return a, s.Catalog.Register(ctx, a)
}

func (s Service) Load(ctx context.Context, id string) ([]byte, bool, error) {
	found, err := s.Catalog.Exists(ctx, id)
	if err != nil || !found {
		return nil, found, err
	}
	data, err := s.Files.Read(id)
	return data, true, err
}
