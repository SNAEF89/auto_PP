package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"auto_PP/inspection-service/config"
	"auto_PP/inspection-service/docs"
	"auto_PP/inspection-service/internal/api"
	"auto_PP/inspection-service/internal/cache"
	"auto_PP/inspection-service/internal/pb/inspectionpb"
	"auto_PP/inspection-service/internal/producer"
	"auto_PP/inspection-service/internal/service"
	"auto_PP/inspection-service/internal/storage"

	"google.golang.org/grpc"
)

func main() {
	db, err := config.OpenDB("inspection_db")
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer db.Close()

	log.Println("Connected to inspection_db")

	// Redis
	redisClient := config.NewRedisClient()
	defer redisClient.Close()

	// Репозиторий автомобилей
	vehicleRepo := storage.NewVehicleRepository(db)

	vehicleCache := cache.NewRedisVehicleCache(
		redisClient,
		5*time.Minute,
	)

	cachedRepo := cache.NewCachedVehicleRepository(
		vehicleRepo,
		vehicleCache,
	)

	vehicleService := service.NewVehicleService(cachedRepo)
	vehicleHandler := api.NewVehicleHandler(vehicleService)

	log.Println("Redis vehicle cache configured")

	// Репозиторий технических осмотров
	inspectionRepo := storage.NewInspectionRepository(db)
	inspectionService := service.NewInspectionService(inspectionRepo)
	inspectionHandler := api.NewInspectionHandler(inspectionService)

	// Kafka Producer
	kafkaSettings := config.LoadKafkaSettings()

	kafkaProducer, err := producer.NewKafkaProducer(
		kafkaSettings.Broker,
		kafkaSettings.Topic,
		inspectionRepo,
	)

	if err != nil {
		log.Fatal("Kafka producer error: ", err)
	}
	defer kafkaProducer.Close()

	go kafkaProducer.Run(context.Background())

	// gRPC-сервер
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
		api.NewGRPCServer(inspectionService),
	)

	go func() {
		log.Println("gRPC server started on " + grpcAddress)

		if err := grpcServer.Serve(listener); err != nil {
			log.Fatal(err)
		}
	}()

	// HTTP-сервер
	mux := http.NewServeMux()

	mux.HandleFunc("GET /health", healthHandler)

	vehicleHandler.RegisterRoutes(mux)
	inspectionHandler.RegisterRoutes(mux)

	// Swagger
	docs.RegisterInspectionSwagger(mux)

	log.Println("Swagger UI: http://localhost:8081/swagger/index.html")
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
