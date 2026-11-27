package server

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/bittukr20/go-gin-boilerplate/app/config"
	"github.com/bittukr20/go-gin-boilerplate/app/db"
	"github.com/bittukr20/go-gin-boilerplate/app/errorhandler"
	healthRoutes "github.com/bittukr20/go-gin-boilerplate/app/health/routes"
	"github.com/bittukr20/go-gin-boilerplate/app/logger"
	appmiddlewares "github.com/bittukr20/go-gin-boilerplate/app/middlewares"
	userRoutes "github.com/bittukr20/go-gin-boilerplate/app/users/routes"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type App struct {
	Router *gin.Engine
}

func Initialize() *App {

	a := &App{}

	gin.SetMode(gin.ReleaseMode)
	a.Router = gin.New()
	a.Router.Use(errorhandler.PanicRecovery())

	a.Router.Use(appmiddlewares.RequestLogger())
	a.Router.Use(appmiddlewares.ResponseLogger())
	a.Router.Use(errorhandler.CustomErrorHandler())

	userRoutes.InitializeRoutes(a.Router)
	healthRoutes.InitializeRoutes(a.Router)

	return a
}

// Run serves requests until SIGTERM or SIGINT, then shuts down gracefully:
// it stops accepting connections, waits for in-flight requests (up to SHUTDOWN_TIMEOUT_IN_MS)
// and closes the database pool. A second signal exits at once.
func (a *App) Run() {
	httpServer := &http.Server{
		Addr:    ":" + config.GetConfig().PORT,
		Handler: a.Router,
	}

	serverFailed := make(chan error, 1)
	go func() {
		serverFailed <- httpServer.ListenAndServe()
	}()

	signals := make(chan os.Signal, 2)
	signal.Notify(signals, syscall.SIGTERM, syscall.SIGINT)

	select {
	case err := <-serverFailed:
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Log.Fatal("Server failed", zap.Error(err))
		}
	case receivedSignal := <-signals:
		logger.Log.Info("Shutdown signal received", zap.String("signal", receivedSignal.String()))
		go forceExitOnSecondSignal(signals)
		shutdownGracefully(httpServer)
	}
}

func forceExitOnSecondSignal(signals <-chan os.Signal) {
	<-signals
	logger.Log.Error("Second shutdown signal received, exiting now")
	os.Exit(1)
}

func shutdownGracefully(httpServer *http.Server) {
	timeout := time.Duration(config.GetConfig().SHUTDOWN_TIMEOUT_IN_MS) * time.Millisecond
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Log.Error("In-flight requests did not finish in time", zap.Error(err))
	}
	if err := db.CloseAppDB(); err != nil {
		logger.Log.Error("Failed to close the database pool", zap.Error(err))
	}
	logger.Log.Info("Shutdown complete")
}
