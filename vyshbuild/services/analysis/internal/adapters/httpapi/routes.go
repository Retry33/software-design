package httpapi

import (
	"encoding/hex"
	"net/http"

	"github.com/google/uuid"

	"vyshbuild/internal/web"
	"vyshbuild/services/analysis/internal/application"
)

func Routes(s application.Service) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /reports", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			ID         string `json:"id"`
			Assignment string `json:"assignment_id"`
			Artifact   string `json:"artifact_id"`
		}
		if err := web.Decode(w, r, &in); err != nil {
			web.Fail(w, err)
			return
		}
		_, err := hex.DecodeString(in.Artifact)
		if uuid.Validate(in.ID) != nil || len(in.Artifact) != 64 || err != nil || in.Assignment == "" {
			web.Fail(w, web.BadRequest("Неверные параметры анализа"))
			return
		}
		report, err := s.Run(r.Context(), in.ID, in.Assignment, in.Artifact)
		if err != nil {
			web.Fail(w, err)
			return
		}
		web.JSON(w, 200, report)
	})
	mux.HandleFunc("GET /reports/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if uuid.Validate(id) != nil {
			web.Fail(w, web.BadRequest("Ожидается UUID"))
			return
		}
		report, ok, err := s.Find(r.Context(), id)
		if err != nil {
			web.Fail(w, err)
			return
		}
		if !ok {
			web.Fail(w, &web.Problem{Status: 404, Code: "report_missing", Message: "Отчёт ещё не создан"})
			return
		}
		web.JSON(w, 200, report)
	})
	mux.HandleFunc("GET /assignments/{id}/reports", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.List(r.Context(), r.PathValue("id"))
		if err != nil {
			web.Fail(w, err)
			return
		}
		web.JSON(w, 200, items)
	})
	return mux
}
