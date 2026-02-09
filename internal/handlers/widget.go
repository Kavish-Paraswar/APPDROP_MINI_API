package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"appdrop-mini-api/internal/utils"
)

type WidgetHandler struct {
	DB *pgxpool.Pool
}

func (h *WidgetHandler) AddWidget(w http.ResponseWriter, r *http.Request) {
	pageID := chi.URLParam(r, "id")

	var body struct {
		Type   string      `json:"type"`
		Config interface{} `json:"config"`
	}

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.WriteError(w, 400, "INVALID_JSON", "Invalid JSON body")
		return
	}

	if !utils.AllowedWidgetTypes[body.Type] {
		utils.WriteError(w, 400, "VALIDATION_ERROR", "Invalid widget type")
		return
	}

	_, err := h.DB.Exec(
		context.Background(),
		`INSERT INTO widgets (page_id, type, position, config)
		 VALUES ($1, $2,
		   (SELECT COALESCE(MAX(position),0)+1 FROM widgets WHERE page_id=$1),
		   $3)`,
		pageID, body.Type, body.Config,
	)

	if err != nil {
		utils.WriteError(w, 500, "DB_ERROR", "Failed to add widget")
		return
	}

	w.WriteHeader(http.StatusCreated)
}
