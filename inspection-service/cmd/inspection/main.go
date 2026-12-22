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
	db, err := openDB("inspection_db")
	if err != nil {
		return fmt.Errorf("database connection: %w", err)
	}
	defer db.Close()
	log.Println("Connected to inspection_db")

	listenAddress := os.Getenv("INSPECTION_GRPC_LISTEN")
	if listenAddress == "" {
		listenAddress = "127.0.0.1:50051"
	}
	grpcListener, err := listen("tcp", listenAddress)
	if err != nil {
		return fmt.Errorf("gRPC listener: %w", err)
	}
	defer grpcListener.Close()

	httpListener, err := listen("tcp", ":8081")
	if err != nil {
		return fmt.Errorf("HTTP listener: %w", err)
	}
	defer httpListener.Close()

	// Cancel local gRPC Gateway connections on every exit path.
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()

	redisClient := config.NewRedisClient()
	defer redisClient.Close()

	vehicleRepo := storage.NewVehicleRepository(db)
	vehicleCache := cache.NewRedisVehicleCache(redisClient, 5*time.Minute)
	cachedRepo := cache.NewCachedVehicleRepository(vehicleRepo, vehicleCache)
	vehicleService := service.NewVehicleService(cachedRepo)
	log.Println("Redis vehicle cache configured")

	inspectionRepo := storage.NewInspectionRepository(db)
	inspectionService := service.NewInspectionService(inspectionRepo)

	kafkaSettings := config.LoadKafkaSettings()
	kafkaProducer, err := producer.NewKafkaProducer(kafkaSettings.Broker, kafkaSettings.Topic, inspectionRepo)
	if err != nil {
		return fmt.Errorf("Kafka producer: %w", err)
	}
	defer kafkaProducer.Close()
	worker := kafkaProducer.Run

	grpcServer := grpc.NewServer()
	defer grpcServer.Stop()
	inspectionpb.RegisterInspectionServiceServer(grpcServer, api.NewGRPCServer(vehicleService, inspectionService))

	gateway, err := api.NewGateway(ctx, grpcListener.Addr().String())
	if err != nil {
		return fmt.Errorf("gateway: %w", err)
	}
	mux := http.NewServeMux()
	mux.Handle("/", gateway)
	docs.RegisterInspectionSwagger(mux)

	httpServer := &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("Swagger UI: http://localhost:8081/swagger/index.html")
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
