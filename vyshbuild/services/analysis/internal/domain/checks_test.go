package domain

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestAnalyze(t *testing.T) {
	for _, test := range []struct {
		name, filename, source string
		pass                   bool
	}{
		{"executable", "cmd/main.go", "package main\nfunc main() {}", true},
		{"syntax error", "main.go", "package main\nfunc main( {", false},
		{"library", "lib.go", "package lib", false},
		{"method", "main.go", "package main\ntype T int\nfunc(T)main(){}", false},
		{"test only", "main_test.go", "package main\nfunc main(){}", false},
		{"unsafe path", "../main.go", "package main\nfunc main(){}", false},
	} {
		t.Run(test.name, func(t *testing.T) {
			var buf bytes.Buffer
			writer := zip.NewWriter(&buf)
			for name, data := range map[string]string{"go.mod": "module example.org/hw\n", test.filename: test.source} {
				file, err := writer.Create(name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = file.Write([]byte(data)); err != nil {
					t.Fatal(err)
				}
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			report := Analyze("id", "hw", buf.Bytes(), []Rule{Module, Sources, Syntax, EntryPoint})
			if report.Success != test.pass {
				t.Fatalf("%+v", report)
			}
		})
	}
}

func TestInvalidZip(t *testing.T) {
	if report := Analyze("id", "hw", []byte("bad"), nil); report.Success || report.Status != "FAILED" {
		t.Fatal(report)
	}
}
