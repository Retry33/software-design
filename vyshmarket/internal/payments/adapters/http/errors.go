package httpapi

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/Retry33/software-design/vyshmarket/internal/payments/domain"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/httpx"
)

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrAccountExists):
		httpx.Error(w, http.StatusConflict, domain.ErrAccountExists.Error())
	case errors.Is(err, domain.ErrAccountNotFound):
		httpx.Error(w, http.StatusNotFound, domain.ErrAccountNotFound.Error())
	case errors.Is(err, domain.ErrInvalidUserID), errors.Is(err, domain.ErrInvalidAmount), errors.Is(err, domain.ErrBalanceOverflow):
		httpx.Error(w, http.StatusBadRequest, err.Error())
	default:
		slog.Error("payments request failed", "error", err)
		httpx.Error(w, http.StatusInternalServerError, "internal server error")
	}
}
