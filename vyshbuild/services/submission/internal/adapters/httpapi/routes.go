package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"vyshbuild/internal/web"
	"vyshbuild/services/submission/internal/application"
	"vyshbuild/services/submission/internal/domain"
)

func Routes(s application.Service) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /submissions", func(w http.ResponseWriter, r *http.Request) {
		var in domain.Submission
		if err := web.Decode(w, r, &in); err != nil {
			web.Fail(w, err)
			return
		}
		saved, err := s.Register(r.Context(), in)
		switch err {
		case application.ErrInvalid:
			web.Fail(w, web.BadRequest("Проверьте поля сдачи"))
		case application.ErrConflict:
			web.Fail(w, &web.Problem{Status: 409, Code: "id_conflict", Message: "Этот ключ уже использован для другой сдачи"})
		case nil:
			web.JSON(w, 201, saved)
		default:
			web.Fail(w, err)
		}
	})
	mux.HandleFunc("GET /submissions/{id}", func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		if uuid.Validate(id) != nil {
			web.Fail(w, web.BadRequest("Ожидается UUID"))
			return
		}
		saved, err := s.Get(r.Context(), id)
		if err == application.ErrMissing {
			err = &web.Problem{Status: 404, Code: "unknown_submission", Message: "Сдача не найдена"}
		}
		if err != nil {
			web.Fail(w, err)
			return
		}
		web.JSON(w, 200, saved)
	})
	mux.HandleFunc("GET /assignments/{id}/submissions", func(w http.ResponseWriter, r *http.Request) {
		items, err := s.List(r.Context(), r.PathValue("id"))
		if err != nil {
			web.Fail(w, err)
			return
		}
		web.JSON(w, 200, items)
	})
	return mux
}
