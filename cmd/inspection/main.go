package main

import (
	"fmt"
	"log"
	"net/http"

	"auto_PP/config"
	"auto_PP/internal/inspection"
)

func main() {
	db, err := config.OpenDB("inspection_db")
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer db.Close()

	log.Println("Connected to inspection_db")

	repo := inspection.NewVehicleRepository(db)
	service := inspection.NewVehicleService(repo)
	handler := inspection.NewVehicleHandler(service)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	handler.RegisterRoutes(mux)

	log.Println("Inspection service started on port 8081")

	err = http.ListenAndServe(":8081", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"service":"inspection","status":"ok"}`)
}
