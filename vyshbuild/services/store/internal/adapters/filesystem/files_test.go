package filesystem

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPutAndRead(t *testing.T) {
	root := t.TempDir()
	d := Directory(root)
	for range 2 {
		if err := d.Put("hash", []byte("data")); err != nil {
			t.Fatal(err)
		}
	}
	got, err := d.Read("hash")
	if err != nil || string(got) != "data" {
		t.Fatalf("read %q: %v", got, err)
	}
	if err := d.Put("missing/hash", nil); err == nil {
		t.Fatal("rename into missing directory succeeded")
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 1 || entries[0].Name() != "hash" {
		t.Fatalf("temporary files left: %v %v", entries, err)
	}
	if err := Directory(filepath.Join(root, "absent")).Put("hash", nil); err == nil {
		t.Fatal("write to missing directory succeeded")
	}
}
