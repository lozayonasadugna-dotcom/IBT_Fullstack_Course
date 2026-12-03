package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/lozayonasadugna-dotcoms/addis-eats-api/day_54/menu_service/internal/menu"
)

type application struct {
	logger *log.Logger
	dishes menu.DishReader
}

func main() {
	addr := os.Getenv("API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	app := &application{
		logger: log.New(os.Stdout, "", log.LstdFlags),
		dishes: menu.NewMemoryStore(),
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      app.routes(),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  time.Minute,
	}

	app.logger.Printf("starting Addis Eats menu service on %s", addr)
	log.Fatal(srv.ListenAndServe())
}
