package httpapi

import (
	"errors"
	"io"
	"net/http"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/httpx"
)

type handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) http.Handler {
	h := &handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /accounts", h.create)
	mux.HandleFunc("POST /accounts/top-up", h.topUp)
	mux.HandleFunc("GET /accounts/balance", h.balance)
	return mux
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	if err := httpx.Decode(w, r, &struct{}{}); err != nil && !errors.Is(err, io.EOF) {
		httpx.Error(w, http.StatusBadRequest, "expected an empty request body")
		return
	}
	view, err := h.service.CreateAccount(r.Context(), httpx.UserID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, view)
}

func (h *handler) topUp(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Amount int64 `json:"amount"`
	}
	if err := httpx.Decode(w, r, &body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	view, err := h.service.TopUp(r.Context(), application.TopUpCommand{
		UserID: httpx.UserID(r),
		Amount: body.Amount,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, view)
}

func (h *handler) balance(w http.ResponseWriter, r *http.Request) {
	view, err := h.service.Balance(r.Context(), httpx.UserID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, view)
}
