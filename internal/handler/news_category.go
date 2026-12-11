package handler

import (
	"encoding/json"
	"net/http"

	"github.com/rakot9/ya-praktikum-diploma-press-pass/internal/model"
	"go.uber.org/zap"
)

func (h *Handler) NewsCatoriesList(w http.ResponseWriter, r *http.Request) {
	categories, err := h.repo.List(r.Context())
	if err != nil {
		h.logger.Error("failed to list news categories", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	if categories == nil {
		categories = make([]model.NewsCategory, 0)
	}

	data, err := json.Marshal(categories)
	if err != nil {
		h.logger.Error("failed to marshal news categories", zap.Error(err))
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(data); err != nil {
		h.logger.Error("failed to write news categories response", zap.Error(err))
	}
}
