package main

import (
	"fmt"
	"net/http"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/adapters/humachi"
	"github.com/go-chi/chi/v5"

	_ "github.com/danielgtaylor/huma/v2/formats/cbor"

	"learning_huma_framework/internal/config"
	"learning_huma_framework/internal/handlers"
	"learning_huma_framework/internal/middleware"
	"learning_huma_framework/internal/service"
	"learning_huma_framework/internal/store"
)

func main() {
	cfg := config.Load()

	router := chi.NewRouter()
	router.Use(middleware.CORS())

	humaConfig := huma.DefaultConfig("Book Management API", "1.0.0")
	if !cfg.IsLocal() {
		humaConfig.DocsPath = ""
		humaConfig.OpenAPIPath = ""
		humaConfig.SchemasPath = ""
	}

	api := humachi.New(router, humaConfig)

	repo := store.NewMemoryRepository()
	bookService := service.NewBookService(repo)
	handlers.RegisterBookRoutes(api, bookService)

	addr := fmt.Sprintf(":%s", cfg.Port)
	fmt.Printf("Book API (in-memory): http://localhost%s\n", addr)
	if cfg.IsLocal() {
		fmt.Printf("Docs: http://localhost%s/docs\n", addr)
		fmt.Printf("Frontend: http://localhost:5173 (run from frontend-dev)\n")
	}
	fmt.Println("Note: data is lost when the server stops.")

	if err := http.ListenAndServe(addr, router); err != nil {
		fmt.Println("error starting server:", err)
	}
}
