package httpapi

import (
	"embed"
	"errors"
	"io"
	"net/http"
	"regexp"
	"strings"

	"github.com/google/uuid"

	"vyshbuild/internal/remote"
	"vyshbuild/internal/web"
	"vyshbuild/services/gateway/internal/application"
)

//go:embed public/*
var assets embed.FS
var identifier = regexp.MustCompile(`^[\pL\pN_-][\pL\pN_.-]{0,63}$`)

type handler struct{ service application.Service }

func Routes(s application.Service) *http.ServeMux {
	h := handler{s}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/v1/submissions", h.upload)
	mux.HandleFunc("GET /api/v1/submissions/{id}", h.byID)
	mux.HandleFunc("GET /api/v1/submissions/{id}/report", h.byID)
	mux.HandleFunc("POST /api/v1/submissions/{id}/analyze", h.byID)
	mux.HandleFunc("GET /api/v1/assignments/{id}/reports", h.summary)
	pages := map[string]string{
		"GET /{$}":          "index.html",
		"GET /reports/{id}": "index.html",
		"GET /app.js":       "app.js",
		"GET /style.css":    "style.css",
		"GET /openapi.yaml": "openapi.yaml",
	}
	for route, file := range pages {
		mux.HandleFunc(route, func(w http.ResponseWriter, r *http.Request) { http.ServeFileFS(w, r, assets, "public/"+file) })
	}
	return mux
}

func (h handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, remote.MaxFile+(64<<10))
	if err := r.ParseMultipartForm(remote.MaxFile + 1); err != nil {
		var limit *http.MaxBytesError
		if errors.As(err, &limit) {
			tooLarge(w)
		} else {
			web.Fail(w, web.BadRequest("Ожидается multipart/form-data"))
		}
		return
	}
	defer r.MultipartForm.RemoveAll()
	student := strings.TrimSpace(r.PostForm.Get("student_id"))
	assignment := strings.TrimSpace(r.PostForm.Get("assignment_id"))
	if !identifier.MatchString(student) || !identifier.MatchString(assignment) {
		web.Fail(w, web.BadRequest("ID студента и задания должны содержать от 1 до 64 букв, цифр, точек, дефисов или подчёркиваний. Первый символ не может быть точкой."))
		return
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		web.Fail(w, web.BadRequest("Прикрепите файл в поле file"))
		return
	}
	defer file.Close()
	if header.Size > remote.MaxFile {
		tooLarge(w)
		return
	}
	if len(header.Filename) > 255 || strings.ContainsRune(header.Filename, 0) {
		web.Fail(w, web.BadRequest("Недопустимое имя файла"))
		return
	}
	data, err := io.ReadAll(file)
	if err != nil {
		web.Fail(w, web.BadRequest("Ошибка чтения файла"))
		return
	}
	key := r.Header.Get("Idempotency-Key")
	if key == "" {
		key = uuid.NewString()
	}
	id, err := uuid.Parse(key)
	if err != nil || len(key) != 36 {
		web.Fail(w, web.BadRequest("Idempotency-Key должен быть UUID"))
		return
	}
	w.Header().Set("Idempotency-Key", id.String())
	ctx, cancel := web.WithDeadline(r)
	defer cancel()
	in := application.Submission{ID: id.String(), Student: student, Assignment: assignment, Filename: header.Filename}
	result, err := h.service.Submit(ctx, in, data)
	respond(w, 201, result, err)
}

func tooLarge(w http.ResponseWriter) {
	web.Fail(w, &web.Problem{Status: 413, Code: "file_limit", Message: "Лимит файла 10 МиБ"})
}

func respond(w http.ResponseWriter, status int, result application.Result, err error) {
	if err == nil {
		web.JSON(w, status, result)
		return
	}
	var problem *web.Problem
	if result.Submission.ID != "" && errors.As(err, &problem) {
		problem.SubmissionID = result.Submission.ID
		problem.Message = "Сдача сохранена. " + problem.Message
	}
	web.Fail(w, err)
}

func (h handler) byID(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		web.Fail(w, web.BadRequest("Ожидается UUID сдачи"))
		return
	}
	ctx, cancel := web.WithDeadline(r)
	defer cancel()
	if r.Method == "POST" {
		result, err := h.service.Retry(ctx, id.String())
		respond(w, 200, result, err)
		return
	}
	var out any
	if strings.HasSuffix(r.URL.Path, "/report") {
		out, err = h.service.Analysis.Report(ctx, id.String())
	} else {
		out, err = h.service.Registry.Get(ctx, id.String())
	}
	if err != nil {
		web.Fail(w, err)
		return
	}
	web.JSON(w, 200, out)
}

func (h handler) summary(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if !identifier.MatchString(id) {
		web.Fail(w, web.BadRequest("Некорректный ID задания"))
		return
	}
	ctx, cancel := web.WithDeadline(r)
	defer cancel()
	out, err := h.service.Summary(ctx, id)
	if err != nil {
		web.Fail(w, err)
		return
	}
	web.JSON(w, 200, out)
}
