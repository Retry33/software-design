package domain

import (
	"archive/zip"
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io"
	"maps"
	"path"
	"slices"
	"strings"
	"time"

	"golang.org/x/mod/modfile"
)

type Check struct {
	Name    string `json:"name"`
	Passed  bool   `json:"passed"`
	Message string `json:"message"`
}

type Report struct {
	Submission string    `json:"submission_id"`
	Assignment string    `json:"assignment_id"`
	Status     string    `json:"status"`
	Success    bool      `json:"success"`
	Checks     []Check   `json:"checks"`
	Created    time.Time `json:"created_at"`
}

type Project map[string][]byte
type Rule func(Project) Check

func Analyze(id, assignment string, data []byte, rules []Rule) Report {
	report := Report{Submission: id, Assignment: assignment, Created: time.Now().UTC(), Status: "FAILED"}
	project, err := readArchive(data)
	if err != nil {
		report.Checks = []Check{{"ZIP", false, err.Error()}}
		return report
	}
	report.Checks = []Check{{"ZIP", true, fmt.Sprintf("Файлов в архиве: %d", len(project))}}
	report.Success = true
	for _, rule := range rules {
		result := rule(project)
		report.Checks = append(report.Checks, result)
		report.Success = report.Success && result.Passed
	}
	if report.Success {
		report.Status = "PASSED"
	}
	return report
}

func readArchive(data []byte) (Project, error) {
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("Файл не является корректным ZIP-архивом")
	}
	if len(reader.File) > 500 {
		return nil, fmt.Errorf("В архиве больше 500 записей")
	}
	project := Project{}
	var remaining int64 = 20 << 20
	for _, f := range reader.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if !f.Mode().IsRegular() || path.IsAbs(f.Name) ||
			path.Clean(f.Name) != f.Name || strings.HasPrefix(f.Name, "../") ||
			f.Name == ".." || strings.Contains(f.Name, "\\") {
			return nil, fmt.Errorf("Недопустимый путь или тип файла")
		}
		if _, exists := project[f.Name]; exists {
			return nil, fmt.Errorf("Повторяющийся путь в ZIP")
		}
		if f.UncompressedSize64 > uint64(remaining) {
			return nil, fmt.Errorf("Распакованный проект превышает 20 МиБ")
		}
		stream, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("Ошибка открытия записи ZIP")
		}
		content, err := io.ReadAll(io.LimitReader(stream, remaining+1))
		stream.Close()
		remaining -= int64(len(content))
		if err != nil || remaining < 0 {
			return nil, fmt.Errorf("Повреждённая или слишком большая запись ZIP")
		}
		project[f.Name] = content
	}
	return project, nil
}

func Module(p Project) Check {
	for _, name := range slices.Sorted(maps.Keys(p)) {
		data := p[name]
		if path.Base(name) == "go.mod" {
			mod, err := modfile.Parse(name, data, nil)
			if err == nil && mod.Module != nil {
				return Check{"Модуль", true, name + " · " + mod.Module.Mod.Path}
			}
		}
	}
	return Check{"Модуль", false, "Отсутствует корректный go.mod с директивой module"}
}

func Sources(p Project) Check {
	n := 0
	for name := range p {
		if strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go") {
			n++
		}
	}
	return Check{"Исходники", n > 0, fmt.Sprintf("Файлов .go без тестов: %d", n)}
}

func Syntax(p Project) Check {
	count := 0
	for _, name := range slices.Sorted(maps.Keys(p)) {
		data := p[name]
		if !strings.HasSuffix(name, ".go") {
			continue
		}
		count++
		if _, err := parser.ParseFile(token.NewFileSet(), name, data, parser.SkipObjectResolution); err != nil {
			return Check{"Синтаксис", false, err.Error()}
		}
	}
	if count == 0 {
		return Check{"Синтаксис", false, "Нет файлов для проверки"}
	}
	return Check{"Синтаксис", true, "Все Go-файлы разобраны без ошибок"}
}

func EntryPoint(p Project) Check {
	for _, name := range slices.Sorted(maps.Keys(p)) {
		data := p[name]
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, data, parser.SkipObjectResolution)
		if err != nil || file.Name.Name != "main" {
			continue
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && fn.Name.Name == "main" && fn.Recv == nil && fn.Body != nil &&
				fn.Type.Params.NumFields() == 0 && fn.Type.Results.NumFields() == 0 && fn.Type.TypeParams == nil {
				return Check{"Точка входа", true, name + " · func main()"}
			}
		}
	}
	return Check{"Точка входа", false, "В пакете main отсутствует функция main() без параметров и результатов"}
}
