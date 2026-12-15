package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"

	"auto_PP/api/inspectionpb"
	"auto_PP/config"
	"auto_PP/internal/inspection"

	"google.golang.org/grpc"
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

	kafkaSettings := config.LoadKafkaSettings()

	producer, err := inspection.NewKafkaProducer(
		kafkaSettings.Broker,
		kafkaSettings.Topic,
		inspectionRepo,
	)

	if err != nil {
		log.Fatal("Kafka producer error: ", err)
	}
	defer producer.Close()

	go producer.Run(context.Background())

	grpcAddress := os.Getenv("INSPECTION_GRPC_LISTEN")
	if grpcAddress == "" {
		grpcAddress = "127.0.0.1:50051"
	}

	listener, err := net.Listen("tcp", grpcAddress)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()

	inspectionpb.RegisterInspectionServiceServer(
		grpcServer,
		inspection.NewGRPCServer(inspectionService),
	)

	go func() {
		log.Println("gRPC server started on " + grpcAddress)

		if err := grpcServer.Serve(listener); err != nil {
			log.Fatal(err)
		}
	}()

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
