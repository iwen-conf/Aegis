package app

import (
	"context"
	"time"

	hertzserver "github.com/cloudwego/hertz/pkg/app/server"

	adkrunner "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/adk/runner"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/parser"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/reporter"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/components/rules"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/observability"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/service"
	httptransport "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/transport/http"
	reviewworkflow "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/workflow/review"
)

type Application struct {
	config  Config
	logger  *observability.Logger
	server  *hertzserver.Hertz
	closers []closeFunc
}

func New() (*Application, error) {
	cfg := LoadConfig()
	logger := observability.NewLogger()

	taskStore, closeTaskStore, err := buildTaskStore(context.Background(), cfg, logger)
	if err != nil {
		return nil, err
	}

	idempotencyStore, closeIdempotencyStore, err := buildIdempotencyStore(context.Background(), cfg, logger)
	if err != nil {
		_ = closeTaskStore()
		return nil, err
	}

	checkpointStore, closeCheckpointStore, err := buildCheckpointStore(context.Background(), cfg, logger)
	if err != nil {
		_ = closeIdempotencyStore()
		_ = closeTaskStore()
		return nil, err
	}

	alertDispatcher, closeAlertDispatcher, err := buildAlertDispatcher(context.Background(), cfg, logger)
	if err != nil {
		_ = closeCheckpointStore()
		_ = closeIdempotencyStore()
		_ = closeTaskStore()
		return nil, err
	}

	retrieverSettingsManager, err := NewRetrieverSettingsManager(context.Background(), cfg, logger)
	if err != nil {
		_ = closeAlertDispatcher()
		_ = closeCheckpointStore()
		_ = closeIdempotencyStore()
		_ = closeTaskStore()
		return nil, err
	}

	promptSettingsManager, err := NewPromptSettingsManager(context.Background(), cfg)
	if err != nil {
		_ = retrieverSettingsManager.Close()
		_ = closeAlertDispatcher()
		_ = closeCheckpointStore()
		_ = closeIdempotencyStore()
		_ = closeTaskStore()
		return nil, err
	}

	llmSettingsManager, err := NewLLMSettingsManager(context.Background(), cfg, logger, retrieverSettingsManager, promptSettingsManager)
	if err != nil {
		_ = retrieverSettingsManager.Close()
		_ = closeAlertDispatcher()
		_ = closeCheckpointStore()
		_ = closeIdempotencyStore()
		_ = closeTaskStore()
		return nil, err
	}
	reportBuilder := reporter.NewBuilder()

	reviewEngine, err := reviewworkflow.NewEngine(
		parser.NewTextParser(),
		rules.NewEvaluator(),
		llmSettingsManager,
		llmSettingsManager,
		alertDispatcher,
		reportBuilder,
		taskStore,
		checkpointStore,
	)
	if err != nil {
		_ = retrieverSettingsManager.Close()
		_ = closeAlertDispatcher()
		_ = closeCheckpointStore()
		_ = closeIdempotencyStore()
		_ = closeTaskStore()
		return nil, err
	}

	reviewService := service.NewReviewService(reviewEngine, taskStore, idempotencyStore, reportBuilder)
	reviewRunner := adkrunner.NewReviewRunner(reviewService)
	knowledgeService := service.NewKnowledgeService(retrieverSettingsManager)
	authConfig, err := buildAuthConfig(cfg)
	if err != nil {
		_ = retrieverSettingsManager.Close()
		_ = closeAlertDispatcher()
		_ = closeCheckpointStore()
		_ = closeIdempotencyStore()
		_ = closeTaskStore()
		return nil, err
	}
	if cfg.AuthDisabled {
		logger.Info("auth.mode", "mode", "explicit_demo", "protected", false)
	}

	handler := httptransport.NewHandler(logger, reviewService, reviewRunner, knowledgeService, llmSettingsManager, promptSettingsManager, retrieverSettingsManager, authConfig)

	server := handler.Routes(
		hertzserver.WithHostPorts(cfg.HTTPAddr),
		hertzserver.WithExitWaitTime(10*time.Second),
		hertzserver.WithMaxRequestBodySize(httptransport.MaxCreateReviewRequestBodyBytes),
	)

	return &Application{
		config: cfg,
		logger: logger,
		server: server,
		closers: []closeFunc{
			retrieverSettingsManager.Close,
			closeAlertDispatcher,
			closeCheckpointStore,
			closeIdempotencyStore,
			closeTaskStore,
		},
	}, nil
}

func (a *Application) Run(ctx context.Context) error {
	a.logger.Info("service.starting", "addr", a.config.HTTPAddr)

	errCh := make(chan error, 1)
	go func() {
		errCh <- a.server.Run()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		a.logger.Info("service.stopping", "reason", "shutdown_signal")
		serverErr := a.server.Shutdown(shutdownCtx)
		closeErr := a.closeResources()
		if serverErr != nil {
			return serverErr
		}
		return closeErr
	case err := <-errCh:
		_ = a.closeResources()
		return err
	}
}

func (a *Application) closeResources() error {
	var result error
	for _, closer := range a.closers {
		if closer == nil {
			continue
		}
		if err := closer(); err != nil && result == nil {
			result = err
		}
	}
	return result
}
