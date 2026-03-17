package main

import (
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	postv1 "github.com/mickamy/go-observability-playground/microservices/gen/post/v1"
	userv1 "github.com/mickamy/go-observability-playground/microservices/gen/user/v1"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	userAddr := os.Getenv("USER_SERVICE_ADDR")
	if userAddr == "" {
		return errors.New("USER_SERVICE_ADDR is required")
	}
	postAddr := os.Getenv("POST_SERVICE_ADDR")
	if postAddr == "" {
		return errors.New("POST_SERVICE_ADDR is required")
	}

	userConn, err := grpc.NewClient(userAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("dial user-service: %w", err)
	}
	defer func() { _ = userConn.Close() }()

	postConn, err := grpc.NewClient(postAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		return fmt.Errorf("dial post-service: %w", err)
	}
	defer func() { _ = postConn.Close() }()

	userClient := userv1.NewUserServiceClient(userConn)
	postClient := postv1.NewPostServiceClient(postConn)

	handler := NewHandler(userClient, postClient)

	mux := http.NewServeMux()
	handler.Register(mux)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = ":8081"
	}

	srv := &http.Server{
		Addr:         addr,
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 30 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	fmt.Printf("gateway listening on %s\n", addr)
	return fmt.Errorf("listen: %w", srv.ListenAndServe())
}
