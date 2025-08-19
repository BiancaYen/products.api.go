package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"hyve-apps/app/adapters/logging"
	"hyve-apps/app/config"
	"hyve-apps/app/drivers/db"
	"hyve-apps/app/service/apps"
	httptransport "hyve-apps/app/transports/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type ApplicationManager interface {
	Build() ApplicationManager
	Serve()
}

type AppOpts struct{}

type Application struct {
	conf         *config.Values
	ctx          context.Context
	db           db.Database
	logger       logging.Logger
	repositories *Repositories
	router       *chi.Mux
	services     *Services
}

func New(c context.Context) ApplicationManager {
	return &Application{ctx: c}
}

type Repositories struct {
	appsRepository apps.Repository
}

type Services struct {
	appsService apps.Service
}

func (a *Application) Build() ApplicationManager {
	// Config
	configFilename := "config.dev"
	if _, err := os.Stat("cmd/config.dev.yml"); err == nil {
		configFilename = "config.dev"
	} else {
		configFilename = "config.default"
	}
	
	conf, err := config.New(configFilename, "./cmd")
	if err != nil {
		log.Fatalf("Unable to load configuration: %v", err)
	}
	a.conf = conf

	// Logger
	a.logger, err = logging.NewLogger(a.conf, nil)
	if err != nil {
		log.Fatalf("Unable to load logger: %v", err)
	}

	a.logger.Info("[App] Loaded config", "sourceFilename", configFilename)

	// Database
	db, err := a.initDatabase()
	if err != nil {
		log.Fatalf("Unable to connect to the database: %v", err)
	}
	a.db = db

	// Initialize repositories
	a.initRepositories()

	// Initialize services
	a.initServices()

	// Initialize router
	a.initRouter()

	a.logger.Info("[App] Application built successfully")

	return a
}

func (a *Application) initDatabase() (db.Database, error) {
	db, err := db.New(a.conf)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize database: %w", err)
	}

	a.logger.Info("[App] Database initialized successfully")
	return db, nil
}

func (a *Application) initRepositories() {
	a.repositories = &Repositories{
		appsRepository: apps.NewRepository(a.db.Queries()),
	}

	a.logger.Info("[App] Repositories initialized successfully")
}

func (a *Application) initServices() {
	a.services = &Services{
		appsService: apps.NewService(a.repositories.appsRepository),
	}

	a.logger.Info("[App] Services initialized successfully")
}

func (a *Application) initRouter() {
	a.router = chi.NewRouter()

	// Middleware
	a.router.Use(middleware.Logger)
	a.router.Use(middleware.Recoverer)
	a.router.Use(middleware.RequestID)
	a.router.Use(middleware.RealIP)
	a.router.Use(middleware.Timeout(60 * time.Second))

	// Health check
	a.router.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("OK"))
	})

	// Apps routes
	appsHandler := httptransport.NewAppsHandler(a.services.appsService)
	appsHandler.RegisterRoutes(a.router)

	a.logger.Info("[App] Router initialized successfully")
}

func (a *Application) Serve() {
	server := &http.Server{
		Addr:    fmt.Sprintf("%s:%d", a.conf.Server.Host, a.conf.Server.Port),
		Handler: a.router,
	}

	// Start server in a goroutine
	go func() {
		a.logger.Info("[App] Starting server", "address", server.Addr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			a.logger.Fatal("[App] Server failed to start", "error", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	a.logger.Info("[App] Shutting down server...")

	// Create a deadline for server shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		a.logger.Error("[App] Server forced to shutdown", "error", err)
	}

	// Close database connection
	if err := a.db.Close(); err != nil {
		a.logger.Error("[App] Failed to close database", "error", err)
	}

	a.logger.Info("[App] Server exited")
}
