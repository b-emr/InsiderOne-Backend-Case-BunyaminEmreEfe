package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/config"
	httpapi "github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/handler"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	// Service implementations will be wired here in a later iteration.
	h := handler.NewHandlers(nil, nil, nil)
	router := httpapi.NewRouter(h)

	srv := &http.Server{
		Addr:         cfg.Addr(),
		Handler:      router,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("listening on %s (%s)", cfg.Addr(), cfg.String())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server: %v", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
