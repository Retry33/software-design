package httpapi

import (
	"net/http"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/application"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/httpx"
)

type handler struct {
	service *application.Service
}

func NewHandler(service *application.Service) http.Handler {
	h := &handler{service: service}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /orders", h.create)
	mux.HandleFunc("GET /orders", h.list)
	mux.HandleFunc("GET /orders/{id}/status", h.status)
	return mux
}

func (h *handler) create(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Amount      int64  `json:"amount"`
		Description string `json:"description"`
	}
	if err := httpx.Decode(w, r, &body); err != nil {
		httpx.Error(w, http.StatusBadRequest, "invalid request body")
		return
	}
	order, err := h.service.Create(r.Context(), application.CreateOrderCommand{
		UserID:      httpx.UserID(r),
		Amount:      body.Amount,
		Description: body.Description,
	})
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, order)
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	orders, err := h.service.List(r.Context(), httpx.UserID(r))
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, orders)
}

func (h *handler) status(w http.ResponseWriter, r *http.Request) {
	order, err := h.service.Status(r.Context(), httpx.UserID(r), r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	httpx.JSON(w, http.StatusOK, order)
}
