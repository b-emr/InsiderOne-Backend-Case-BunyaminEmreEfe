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
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/http/ops"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llmprovider"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/llmwiring"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/repository/postgres"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/service"
	"github.com/b-emr/InsiderOne-Backend-Case-BunyaminEmreEfe/internal/simulation"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	startupCtx, startupCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer startupCancel()

	db, err := postgres.Open(startupCtx, cfg.DSN())
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer db.Close()
	log.Println("database: connected")

	teamRepo := postgres.NewTeamRepository(db)
	userRepo := postgres.NewUserRepository(db)
	matchRepo := postgres.NewMatchRepository(db)
	leagueRepo := postgres.NewLeagueRepository(db)

	sim := simulation.NewStrengthSimulator()

	leagueSvc := service.NewLeagueService(teamRepo, matchRepo, leagueRepo, sim, cfg.SimSeed)
	matchSvc := service.NewMatchService(matchRepo, teamRepo, leagueRepo)
	predictionSvc := service.NewPredictionService(teamRepo, matchRepo, leagueRepo, sim, 0, cfg.SimSeed)

	leagueUISvc := service.NewLeagueUIComposer(leagueSvc, matchSvc, predictionSvc)
	teamSvc := service.NewTeamService(teamRepo, leagueSvc, matchSvc)
	authSvc := service.NewAuthService(userRepo, cfg.JWTSecret, cfg.JWTExpiresInMinutes)

	llmClient, err := llmprovider.NewClient(cfg.LLM)
	if err != nil {
		log.Fatalf("llm: %v", err)
	}

	llmContextBuilder := llmwiring.NewLeagueContextBuilderFromServices(leagueSvc, matchSvc, predictionSvc, teamRepo)
	llmSvc := service.NewLLMService(cfg.LLM, llmClient, llmContextBuilder)

	h := handler.NewHandlers(authSvc, leagueSvc, matchSvc, predictionSvc, leagueUISvc, teamSvc, llmSvc)
	router := httpapi.NewRouter(h, httpapi.RouterOptions{
		Auth: authSvc,
		Ops: ops.Handlers{
			Build: cfg.BuildInfo(),
			DBPing: func(ctx context.Context) error {
				return db.PingContext(ctx)
			},
		},
	})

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

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
