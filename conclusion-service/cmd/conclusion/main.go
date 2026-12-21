package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"

	"auto_PP/conclusion-service/config"
	"auto_PP/conclusion-service/docs"
	"auto_PP/conclusion-service/internal/api"
	"auto_PP/conclusion-service/internal/clients"
	"auto_PP/conclusion-service/internal/consumer"
	"auto_PP/conclusion-service/internal/pb/conclusionpb"
	"auto_PP/conclusion-service/internal/service"
	"auto_PP/conclusion-service/internal/storage"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	db, err := config.OpenDB("conclusion_db")
	if err != nil {
		log.Fatal("Database connection error: ", err)
	}
	defer db.Close()

	log.Println("Connected to conclusion_db")

	// gRPC-клиент
	grpcAddress := os.Getenv("INSPECTION_GRPC_ADDRESS")
	if grpcAddress == "" {
		grpcAddress = "127.0.0.1:50051"
	}

	conn, err := grpc.NewClient(
		grpcAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	log.Println("gRPC client configured: " + grpcAddress)

	client := clients.NewGRPCInspectionClient(conn)

	// Репозиторий и сервис заключений
	repo := storage.NewConclusionRepository(db)
	conclusionService := service.NewConclusionService(repo, client)

	// Kafka Consumer
	kafkaSettings := config.LoadKafkaSettings()

	go consumer.RunKafkaConsumer(
		context.Background(),
		kafkaSettings.Broker,
		kafkaSettings.Topic,
		kafkaSettings.GroupID,
		conclusionService,
	)

	// gRPC server of the conclusion service.
	listenAddress := os.Getenv("CONCLUSION_GRPC_LISTEN")
	if listenAddress == "" {
		listenAddress = "127.0.0.1:50052"
	}
	listener, err := net.Listen("tcp", listenAddress)
	if err != nil {
		log.Fatal(err)
	}
	grpcServer := grpc.NewServer()
	defer grpcServer.Stop()
	conclusionpb.RegisterConclusionServiceServer(grpcServer, api.NewGRPCServer(conclusionService))
	go func() {
		log.Println("gRPC server started on " + listenAddress)
		if err := grpcServer.Serve(listener); err != nil {
			log.Fatal(err)
		}
	}()

	// HTTP requests are forwarded to the local gRPC server.
	gateway, err := api.NewGateway(context.Background(), listener.Addr().String())
	if err != nil {
		log.Fatal("Gateway error: ", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", gateway)

	// Swagger
	docs.RegisterConclusionSwagger(mux)

	log.Println("Swagger UI: http://localhost:8082/swagger/index.html")
	log.Println("Conclusion service started on port 8082")

	err = http.ListenAndServe(":8082", mux)
	if err != nil {
		log.Fatal(err)
	}
}
