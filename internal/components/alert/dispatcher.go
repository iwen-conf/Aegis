package alert

import (
	"context"
	"fmt"
	"time"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type Dispatcher struct{}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{}
}

func (d *Dispatcher) SendHumanReviewAlert(_ context.Context, task *domain.ContractReviewTask) (*domain.AlertResult, error) {
	return &domain.AlertResult{
		Status:  "queued",
		Message: fmt.Sprintf("系统已记录人工复核请求，请尽快处理任务 %s。", task.TaskID),
		SentAt:  time.Now(),
	}, nil
}
