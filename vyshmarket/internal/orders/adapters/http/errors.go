package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Retry33/software-design/vyshmarket/internal/orders/domain"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/httpx"
)

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrOrderNotFound):
		httpx.Error(w, http.StatusNotFound, domain.ErrOrderNotFound.Error())
	case errors.Is(err, domain.ErrInvalidUserID), errors.Is(err, domain.ErrInvalidOrderID),
		errors.Is(err, domain.ErrInvalidAmount), errors.Is(err, domain.ErrInvalidDescription):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("order request failed", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
