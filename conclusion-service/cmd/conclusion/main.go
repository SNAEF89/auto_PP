package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

// serveFunc keeps server startup separate from application configuration.
type serveFunc func(context.Context, *http.Server, net.Listener, *grpc.Server, net.Listener, func(context.Context)) error

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := run(ctx, config.OpenDB, net.Listen, serveServers); err != nil {
		log.Fatal(err)
	}
}

func run(
	ctx context.Context,
	openDB func(string) (*sql.DB, error),
	listen func(string, string) (net.Listener, error),
	serve serveFunc,
) error {
	db, err := openDB("conclusion_db")
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}
	defer db.Close()
	log.Println("Connected to conclusion_db")

	listenAddress := os.Getenv("CONCLUSION_GRPC_LISTEN")
	if listenAddress == "" {
		listenAddress = "127.0.0.1:50052"
	}
	grpcListener, err := listen("tcp", listenAddress)
	if err != nil {
		return fmt.Errorf("gRPC listener: %w", err)
	}
	defer grpcListener.Close()

	httpListener, err := listen("tcp", ":8082")
	if err != nil {
		return fmt.Errorf("HTTP listener: %w", err)
	}
	defer httpListener.Close()

	// Cancel local gRPC Gateway connections on every exit path.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	grpcAddress := os.Getenv("INSPECTION_GRPC_ADDRESS")
	if grpcAddress == "" {
		grpcAddress = "127.0.0.1:50051"
	}
	conn, err := grpc.NewClient(grpcAddress, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return fmt.Errorf("inspection gRPC client: %w", err)
	}
	defer conn.Close()
	log.Println("gRPC client configured: " + grpcAddress)

	client := clients.NewGRPCInspectionClient(conn)
	repo := storage.NewConclusionRepository(db)
	conclusionService := service.NewConclusionService(repo, client)

	kafkaSettings := config.LoadKafkaSettings()
	worker := func(ctx context.Context) {
		consumer.RunKafkaConsumer(ctx, kafkaSettings.Broker, kafkaSettings.Topic, kafkaSettings.GroupID, conclusionService)
	}

	grpcServer := grpc.NewServer()
	defer grpcServer.Stop()
	conclusionpb.RegisterConclusionServiceServer(grpcServer, api.NewGRPCServer(conclusionService))

	gateway, err := api.NewGateway(ctx, grpcListener.Addr().String())
	if err != nil {
		return fmt.Errorf("gateway: %w", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", gateway)
	docs.RegisterConclusionSwagger(mux)

	httpServer := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Swagger UI: http://localhost:8082/swagger/index.html")
	return serve(ctx, httpServer, httpListener, grpcServer, grpcListener, worker)
}

// Both transport servers and the Kafka worker share the application lifetime.
func serveServers(
	ctx context.Context,
	httpServer *http.Server,
	httpListener net.Listener,
	grpcServer *grpc.Server,
	grpcListener net.Listener,
	worker func(context.Context),
) error {
	return supervise(ctx, httpServer, httpListener, grpcServer, grpcListener, worker)
}

type httpRuntime interface {
	Serve(net.Listener) error
	Shutdown(context.Context) error
	Close() error
}

type grpcRuntime interface {
	Serve(net.Listener) error
	Stop()
}

func supervise(
	ctx context.Context,
	httpServer httpRuntime,
	httpListener net.Listener,
	grpcServer grpcRuntime,
	grpcListener net.Listener,
	worker func(context.Context),
) error {
	ctx, cancel := context.WithCancel(ctx)
	workerDone := make(chan struct{})
	go func() {
		defer close(workerDone)
		worker(ctx)
	}()
	defer func() {
		cancel()
		grpcServer.Stop()
		_ = httpServer.Close()
		<-workerDone
	}()

	serverErrors := make(chan error, 2)
	go func() {
		log.Println("gRPC server started on " + grpcListener.Addr().String())
		serverErrors <- grpcServer.Serve(grpcListener)
	}()
	go func() {
		log.Println("HTTP server started on " + httpListener.Addr().String())
		serverErrors <- httpServer.Serve(httpListener)
	}()

	select {
	case err := <-serverErrors:
		return err
	case <-ctx.Done():
		shutdownCtx, stop := context.WithTimeout(context.Background(), 5*time.Second)
		defer stop()
		return httpServer.Shutdown(shutdownCtx)
	}
}
