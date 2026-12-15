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

	vehicleRepo := inspection.NewVehicleRepository(db)
	vehicleService := inspection.NewVehicleService(vehicleRepo)
	vehicleHandler := inspection.NewVehicleHandler(vehicleService)

	inspectionRepo := inspection.NewInspectionRepository(db)
	inspectionService := inspection.NewInspectionService(inspectionRepo)
	inspectionHandler := inspection.NewInspectionHandler(inspectionService)

	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	vehicleHandler.RegisterRoutes(mux)
	inspectionHandler.RegisterRoutes(mux)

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
