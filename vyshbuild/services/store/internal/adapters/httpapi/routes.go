package httpapi

import (
	"io"
	"net/http"

	"vyshbuild/internal/remote"
	"vyshbuild/internal/web"
	"vyshbuild/services/store/internal/application"
)

func Routes(s application.Service) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /artifacts", func(w http.ResponseWriter, r *http.Request) {
		data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, remote.MaxFile))
		if err != nil {
			web.Fail(w, &web.Problem{Status: 413, Code: "file_limit", Message: "Не удалось прочитать файл. Лимит 10 МиБ"})
			return
		}
		a, err := s.Save(r.Context(), data)
		if err != nil {
			web.Fail(w, err)
			return
		}
		web.JSON(w, 201, a)
	})
	mux.HandleFunc("GET /artifacts/{id}", func(w http.ResponseWriter, r *http.Request) {
		data, ok, err := s.Load(r.Context(), r.PathValue("id"))
		if err != nil {
			web.Fail(w, err)
			return
		}
		if !ok {
			web.Fail(w, &web.Problem{Status: 404, Code: "artifact_missing", Message: "Файл не найден"})
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Write(data)
	})
	return mux
}
