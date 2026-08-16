package main

import (
	"log"
	"net/http"
	"os"

	"github.com/1260124186-cc/tool-library-service-20260816/internal/service"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/store"
	"github.com/1260124186-cc/tool-library-service-20260816/internal/transport"
)

func main() {
	repo := store.NewMemoryRepository()
	loanService := service.NewLoanService(repo)
	toolService := service.NewToolService(repo)
	handler := transport.NewHandler(loanService, toolService)
	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("tool library service listening on %s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		log.Fatal(err)
	}
}
