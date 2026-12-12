package application

import (
	"context"
	"errors"
	"testing"

	"vyshbuild/services/store/internal/domain"
)

type memoryFiles struct {
	data     map[string][]byte
	writeErr error
}

func (f memoryFiles) Put(id string, data []byte) error {
	if f.writeErr != nil {
		return f.writeErr
	}
	f.data[id] = data
	return nil
}

func (f memoryFiles) Read(id string) ([]byte, error) {
	data, ok := f.data[id]
	if !ok {
		return nil, errors.New("file lost")
	}
	return data, nil
}

type catalog struct {
	registered domain.Artifact
	err        error
}

func (c *catalog) Register(ctx context.Context, a domain.Artifact) error {
	if c.err == nil {
		c.registered = a
	}
	return c.err
}

func (c *catalog) Exists(ctx context.Context, id string) (bool, error) {
	return c.registered.ID == id, c.err
}

func TestSaveAndLoad(t *testing.T) {
	c := &catalog{}
	files := memoryFiles{data: map[string][]byte{}}
	s := Service{Files: files, Catalog: c}
	ctx := t.Context()
	a, err := s.Save(ctx, []byte("file"))
	if err != nil || a.ID == "" || a != c.registered {
		t.Fatalf("save: %+v, %v", a, err)
	}
	if data, found, err := s.Load(ctx, a.ID); err != nil || !found || string(data) != "file" {
		t.Fatalf("load: %q, %v, %v", data, found, err)
	}
	if _, found, err := s.Load(ctx, "unknown"); err != nil || found {
		t.Fatalf("unknown: %v, %v", found, err)
	}
	delete(files.data, a.ID)
	if _, _, err := s.Load(ctx, a.ID); err == nil {
		t.Fatal("missing file must surface a storage error")
	}
}

func TestWriteFailureStopsRegistration(t *testing.T) {
	errDisk := errors.New("disk full")
	c := &catalog{}
	s := Service{Files: memoryFiles{writeErr: errDisk}, Catalog: c}
	if _, err := s.Save(t.Context(), []byte("test")); !errors.Is(err, errDisk) || c.registered.ID != "" {
		t.Fatalf("registered %+v, err %v", c.registered, err)
	}
}

func TestCatalogFailureIsNotReportedAsMissing(t *testing.T) {
	offline := errors.New("catalog offline")
	s := Service{Files: memoryFiles{data: map[string][]byte{}}, Catalog: &catalog{err: offline}}
	a, err := s.Save(t.Context(), []byte("file"))
	if !errors.Is(err, offline) {
		t.Fatal(err)
	}
	if _, _, err := s.Load(t.Context(), a.ID); !errors.Is(err, offline) {
		t.Fatal(err)
	}
}
