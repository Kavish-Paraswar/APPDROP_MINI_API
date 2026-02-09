package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"appdrop-mini-api/internal/models"
	"appdrop-mini-api/internal/utils"
)

type PageHandler struct {
	DB *pgxpool.Pool
}

func (h *PageHandler) CreatePage(w http.ResponseWriter, r *http.Request) {
	var body models.Page

	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		utils.WriteError(w, 400, "INVALID_JSON", "Invalid JSON body")
		return
	}

	if body.Name == "" || body.Route == "" {
		utils.WriteError(w, 400, "VALIDATION_ERROR", "Name and route are required")
		return
	}

	_, err := h.DB.Exec(
		context.Background(),
		`INSERT INTO pages (name, route, is_home) VALUES ($1, $2, $3)`,
		body.Name, body.Route, body.IsHome,
	)

	if err != nil {
		utils.WriteError(w, 409, "VALIDATION_ERROR", "Route exists or home page conflict")
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func (h *PageHandler) ListPages(w http.ResponseWriter, r *http.Request) {
	rows, err := h.DB.Query(
		context.Background(),
		`SELECT id, name, route, is_home FROM pages`,
	)
	if err != nil {
		utils.WriteError(w, 500, "DB_ERROR", err.Error())
		return
	}

	defer rows.Close()

	var pages []models.Page
	for rows.Next() {
		var p models.Page
		_ = rows.Scan(&p.ID, &p.Name, &p.Route, &p.IsHome)
		pages = append(pages, p)
	}

	_ = json.NewEncoder(w).Encode(pages)
}

func (h *PageHandler) GetPage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var p models.Page
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT id, name, route, is_home FROM pages WHERE id=$1`,
		id,
	).Scan(&p.ID, &p.Name, &p.Route, &p.IsHome)

	if err != nil {
		utils.WriteError(w, 404, "NOT_FOUND", "Page not found")
		return
	}

	rows, _ := h.DB.Query(
		context.Background(),
		`SELECT id, page_id, type, position, config
		 FROM widgets WHERE page_id=$1 ORDER BY position`,
		id,
	)
	defer rows.Close()

	for rows.Next() {
		var wdg models.Widget
		_ = rows.Scan(&wdg.ID, &wdg.PageID, &wdg.Type, &wdg.Position, &wdg.Config)
		p.Widgets = append(p.Widgets, wdg)
	}

	_ = json.NewEncoder(w).Encode(p)
}

func (h *PageHandler) DeletePage(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")

	var isHome bool
	err := h.DB.QueryRow(
		context.Background(),
		`SELECT is_home FROM pages WHERE id=$1`,
		id,
	).Scan(&isHome)

	if err != nil {
		utils.WriteError(w, 404, "NOT_FOUND", "Page not found")
		return
	}

	if isHome {
		utils.WriteError(w, 400, "VALIDATION_ERROR", "Cannot delete home page")
		return
	}

	_, _ = h.DB.Exec(context.Background(), `DELETE FROM pages WHERE id=$1`, id)
	w.WriteHeader(http.StatusNoContent)
}
