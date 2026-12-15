package main

import (
	"fmt"
	"log"
	"net/http"

	"auto_PP/config"
	"auto_PP/internal/conclusion"
)

func main() {
	db, err := config.OpenDB("conclusion_db")
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer db.Close()

	log.Println("Connected to conclusion_db")

	repo := conclusion.NewConclusionRepository(db)
	service := conclusion.NewConclusionService(repo)
	handler := conclusion.NewConclusionHandler(service)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)
	handler.RegisterRoutes(mux)

	log.Println("Conclusion service started on port 8082")

	err = http.ListenAndServe(":8082", mux)
	if err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"service":"conclusion","status":"ok"}`)
}
