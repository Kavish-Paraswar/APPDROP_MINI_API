package models

type Widget struct {
	ID       string      `json:"id"`
	PageID   string      `json:"page_id"`
	Type     string      `json:"type"`
	Position int         `json:"position"`
	Config   interface{} `json:"config,omitempty"`
}
