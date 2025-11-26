package main

import (
	"context"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	log "github.com/sirupsen/logrus"
	"google.golang.org/grpc"

	"orderService/api/proto/orderservicepb"
	grpchandler "orderService/pkg/orderservice/grpc"
	"orderService/pkg/orderservice/repository"
	"orderService/pkg/orderservice/service"
	"orderService/pkg/orderservice/transport"
)

func getKillSignalChan() chan os.Signal {
	killSignalChan := make(chan os.Signal, 1)
	signal.Notify(killSignalChan, os.Interrupt, syscall.SIGTERM)
	return killSignalChan
}

func waitForKillSignal(killSignalChan <-chan os.Signal) {
	killSignal := <-killSignalChan
	switch killSignal {
	case os.Interrupt:
		log.Info("got SIGINT...")
	case syscall.SIGTERM:
		log.Info("got SIGTERM...")
	}
}

func startHTTPServer(serverURL string, svc *service.Service) *http.Server {
	router := transport.Router(svc)
	srv := &http.Server{
		Addr:    serverURL,
		Handler: router,
	}

	go func() {
		log.Info("Starting HTTP server on ", serverURL)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("HTTP server failed to start: ", err)
		}
	}()

	return srv
}

func startGRPCServer(serverURL string, svc *service.Service) *grpc.Server {
	log.Info("123")
	
	grpcServer := grpc.NewServer()
	log.Info("gRPC instance")

	grpcHandler := grpchandler.NewHandler(svc)
	log.Info("Создан")
	orderservicepb.RegisterOrderServiceServer(grpcServer, grpcHandler)
	log.Info("Re")

	go func() {
		log.Info("port: ", serverURL)
		listener, err := net.Listen("tcp", serverURL)
		if err != nil {
			log.Error("Failed to listen on gRPC port: ", err)
			return
		}
		log.Info("Успех: ", serverURL)

		if err := grpcServer.Serve(listener); err != nil {
			log.Error("gRPC server failed to start: ", err)
			return
		}
	}()

	return grpcServer
}

func main() {
	log.SetFormatter(&log.JSONFormatter{})

	file, err := os.OpenFile("my.log", os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o666)
	if err != nil {
		log.Fatal("Failed to open log file: ", err)
	}
	log.SetOutput(file)
	defer file.Close()

	repo := repository.NewInMemoryRepository()
	svc := service.NewService(repo)

	httpServerURL := ":8000"
	httpSrv := startHTTPServer(httpServerURL, svc)

	grpcServerURL := ":8001"
	grpcSrv := startGRPCServer(grpcServerURL, svc)

	killSignalChan := getKillSignalChan()
	waitForKillSignal(killSignalChan)

	log.Info("Shutting down servers...")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := httpSrv.Shutdown(ctx); err != nil {
		log.Error("HTTP server forced to shutdown: ", err)
	}

	grpcSrv.GracefulStop()

	log.Info("Servers exited properly")
}
