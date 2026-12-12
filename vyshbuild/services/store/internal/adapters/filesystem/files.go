package filesystem

import (
	"os"
	"path/filepath"
)

type Directory string

func (d Directory) Put(id string, data []byte) error {
	file, err := os.CreateTemp(string(d), ".upload-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, err = file.Write(data)
	closeErr := file.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), filepath.Join(string(d), id))
}

func (d Directory) Read(id string) ([]byte, error) { return os.ReadFile(filepath.Join(string(d), id)) }
