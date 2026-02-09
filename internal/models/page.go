package models

type Page struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Route   string   `json:"route"`
	IsHome  bool     `json:"is_home"`
	Widgets []Widget `json:"widgets,omitempty"`
}
