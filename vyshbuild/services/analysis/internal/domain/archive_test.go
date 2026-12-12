package domain

import (
	"archive/zip"
	"bytes"
	"fmt"
	"testing"
)

func TestArchiveValidation(t *testing.T) {
	for _, tc := range []struct {
		name     string
		count    int
		filename string
		valid    bool
	}{
		{"directory", 1, "src/", true},
		{"duplicate", 2, "main.go", false},
		{"entry limit", 501, "", false},
		{"absolute path", 1, "/main.go", false},
		{"invalid separator", 1, "src\\main.go", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			writer := zip.NewWriter(&buf)
			for i := 0; i < tc.count; i++ {
				name := tc.filename
				if name == "" {
					name = fmt.Sprintf("file%d", i)
				}
				if _, err := writer.Create(name); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			project, err := readArchive(buf.Bytes())
			if (err == nil) != tc.valid || len(project) != 0 {
				t.Fatalf("expected valid=%v, got %v, %d files", tc.valid, err, len(project))
			}
		})
	}
}

func TestRulesRequireModuleSourcesAndExecutable(t *testing.T) {
	p := Project{"go.mod": []byte("go 1.22\n"), "README.md": []byte("hello")}
	for _, rule := range []Rule{Module, Sources, Syntax, EntryPoint} {
		if result := rule(p); result.Passed || result.Message == "" {
			t.Errorf("unexpected result %+v", result)
		}
	}
	p["go.mod"] = []byte("module example.org/hw")
	p["main.go"] = []byte("package main\nfunc main(arg int){}")
	if !Module(p).Passed || !Syntax(p).Passed || EntryPoint(p).Passed {
		t.Fatal("main with arguments is syntactically valid but not an entry point")
	}
}

func TestArchiveRejectsCorruptFile(t *testing.T) {
	var buf bytes.Buffer
	writer := zip.NewWriter(&buf)
	file, err := writer.CreateHeader(&zip.FileHeader{Name: "main.go", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	body := []byte("package main")
	if _, err := file.Write(body); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}

	// Change the stored data while keeping the original CRC in the ZIP directory.
	data := buf.Bytes()
	offset := bytes.Index(data, body)
	if offset < 0 {
		t.Fatal("missing test file contents")
	}
	data[offset] ^= 1
	if _, err := readArchive(data); err == nil {
		t.Fatal("archive with an invalid checksum accepted")
	}
}
