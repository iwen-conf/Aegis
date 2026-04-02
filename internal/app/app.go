package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/alert"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/parser"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/reporter"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/rules"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/infrastructure/memory"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/service"
	httptransport "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/transport/http"
	reviewworkflow "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/review"
)

type Application struct {
	config Config
	logger *observability.Logger
	server *http.Server
}

func New() (*Application, error) {
	cfg := LoadConfig()
	logger := observability.NewLogger()

	taskStore := memory.NewTaskStore()
	checkpointStore := memory.NewCheckpointStore()

	reviewEngine, err := reviewworkflow.NewEngine(
		parser.NewTextParser(),
		rules.NewEvaluator(),
		rules.NewSpecialistReviewer(),
		alert.NewDispatcher(),
		reporter.NewBuilder(),
		taskStore,
		checkpointStore,
	)
	if err != nil {
		return nil, err
	}

	reviewService := service.NewReviewService(reviewEngine, taskStore)
	handler := httptransport.NewHandler(logger, reviewService)

	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           handler.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Application{
		config: cfg,
		logger: logger,
		server: server,
	}, nil
}

func (a *Application) Run(ctx context.Context) error {
	a.logger.Info("service.starting", "addr", a.config.HTTPAddr)

	errCh := make(chan error, 1)
	go func() {
		if err := a.server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			errCh <- err
			return
		}
		errCh <- nil
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		a.logger.Info("service.stopping", "reason", "shutdown_signal")
		return a.server.Shutdown(shutdownCtx)
	case err := <-errCh:
		return err
	}
}
