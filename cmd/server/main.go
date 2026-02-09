package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"appdrop-mini-api/internal/db"
	"appdrop-mini-api/internal/handlers"
)

func main() {
	database, err := db.Connect()
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	r := chi.NewRouter()

	pageHandler := &handlers.PageHandler{DB: database}
	widgetHandler := &handlers.WidgetHandler{DB: database}

	r.Post("/pages", pageHandler.CreatePage)
	r.Get("/pages", pageHandler.ListPages)
	r.Get("/pages/{id}", pageHandler.GetPage)
	r.Delete("/pages/{id}", pageHandler.DeletePage)

	r.Post("/pages/{id}/widgets", widgetHandler.AddWidget)

	log.Println("Server running on :8080")
	http.ListenAndServe(":8080", r)
}
