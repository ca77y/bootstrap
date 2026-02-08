package main

import (
	"bootstrap/ent"
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"bootstrap/internal/api"
	"bootstrap/internal/common/config"
	"bootstrap/internal/common/database"
	chttp "bootstrap/internal/common/http"
	"bootstrap/internal/common/llmruntime"
	"bootstrap/internal/common/logging"
	"bootstrap/internal/queue"
	"bootstrap/internal/scheduler"

	"github.com/clerk/clerk-sdk-go/v2"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"go.uber.org/zap"
)

func setupApiServer() *echo.Echo {
	app := echo.New()
	app.HideBanner = true
	app.HTTPErrorHandler = func(err error, c echo.Context) {
		_ = chttp.ErrorHandler(c, err)
	}
	app.Use(middleware.CORSWithConfig(middleware.CORSConfig{
		AllowOrigins: []string{"*"},
		AllowMethods: []string{
			http.MethodGet,
			http.MethodPost,
			http.MethodPut,
			http.MethodPatch,
			http.MethodDelete,
			http.MethodOptions,
		},
		AllowHeaders: []string{
			echo.HeaderOrigin,
			echo.HeaderContentType,
			echo.HeaderAccept,
			echo.HeaderAuthorization,
		},
	}))
	app.Use(middleware.Recover())

	if config.IsDevelopment() {
		app.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
			Format: logging.DevelopmentFormat,
			Output: os.Stdout,
		}))
	} else {
		app.Use(middleware.LoggerWithConfig(middleware.LoggerConfig{
			Format: logging.ProductionFormat,
		}))
	}

	return app
}

func gracefulShutdown(app *echo.Echo, databaseClient *ent.Client, schedulerInstance *scheduler.Scheduler, queueClient *queue.Client) {
	settings := config.Settings

	signalContext, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-signalContext.Done()

	workerShutdownContext, workerCancel := context.WithTimeout(context.Background(), settings.Lifecycle.WorkerShutdownTimeout)
	defer workerCancel()

	if schedulerInstance != nil {
		if err := schedulerInstance.Stop(workerShutdownContext); err != nil {
			zap.S().Errorf("scheduler forced shutdown with error: %v", err)
		} else {
			zap.S().Info("scheduler shutdown successfully")
		}
	}

	if queueClient != nil {
		if err := queueClient.Shutdown(workerShutdownContext); err != nil {
			zap.S().Errorf("queue forced shutdown with error: %v", err)
		} else {
			zap.S().Info("queue shutdown successfully")
		}
	}

	apiShutdownContext, apiCancel := context.WithTimeout(context.Background(), settings.Lifecycle.ApiShutdownTimeout)
	defer apiCancel()

	if err := app.Shutdown(apiShutdownContext); err != nil {
		zap.S().Errorf("api server forced shutdown with error: %v", err)
	} else {
		zap.S().Info("api server shutdown successfully")
	}

	if err := database.Close(apiShutdownContext, databaseClient); err != nil {
		zap.S().Errorf("database forced shutdown with error: %v", err)
	} else {
		zap.S().Info("database shutdown successfully")
	}
}

func main() {
	settings := config.Settings
	logging.Init()

	if settings.Auth.ClerkSecretKey == "" {
		zap.S().Warn("AUTH__CLERK_SECRET_KEY is not set; protected API routes will not work correctly")
	} else {
		clerk.SetKey(settings.Auth.ClerkSecretKey)
	}

	ctx := context.Background()

	databaseClient, err := database.Connect(ctx, settings.Datastores.DatabaseURL)
	if err != nil {
		zap.S().Errorf("failed to connect database: %v", err)
		os.Exit(1)
	}

	if err := database.Migrate(ctx, databaseClient); err != nil {
		zap.S().Errorf("failed to run database migration: %v", err)
		os.Exit(1)
	}

	runtime, err := llmruntime.New(ctx)
	if err != nil {
		if errors.Is(err, llmruntime.ErrMissingAPIKey) {
			zap.S().Warn("LLM runtime is disabled because SERVICES__GOOGLE_GENAI_API_KEY is not configured")
		} else {
			zap.S().Warnf("LLM runtime failed to initialize: %v", err)
		}
	}

	var queueClient *queue.Client
	if settings.Queue.Enabled {
		queueClient, err = queue.NewClient(ctx, queue.Options{
			DatabaseURL: settings.Datastores.DatabaseURL,
			WorkerCount: settings.Queue.WorkerCount,
			JobTimeout:  settings.Queue.JobTimeout,
		})
		if err != nil {
			zap.S().Errorf("failed to initialize queue: %v", err)
			os.Exit(1)
		}
	}

	schedulerOptions := scheduler.Options{
		Enabled:           settings.Scheduler.Enabled,
		HeartbeatInterval: settings.Scheduler.HeartbeatInterval,
		TaskTimeout:       settings.Scheduler.TaskTimeout,
	}

	schedulerInstance, err := scheduler.New(schedulerOptions.Enabled)
	if err != nil {
		zap.S().Errorf("failed to initialize scheduler: %v", err)
		os.Exit(1)
	}

	schedulerJobs, err := scheduler.GenerateJobs(schedulerOptions, queueClient)
	if err != nil {
		zap.S().Errorf("failed to generate scheduler jobs: %v", err)
		os.Exit(1)
	}

	if err := schedulerInstance.Start(ctx, schedulerJobs); err != nil {
		zap.S().Errorf("failed to start scheduler: %v", err)
		os.Exit(1)
	}

	app := setupApiServer()
	api.RegisterRoutes(app, databaseClient, runtime)

	go func() {
		zap.S().Infof("api server listening on http://localhost:%s", settings.ApiPort)
		if err := app.Start(":" + settings.ApiPort); err != nil && err != http.ErrServerClosed {
			zap.S().Errorf("api server failed: %v", err)
		}
	}()

	gracefulShutdown(app, databaseClient, schedulerInstance, queueClient)
}
