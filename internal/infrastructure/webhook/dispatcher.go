package webhook

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const defaultHTTPTimeout = 5 * time.Second

type Dispatcher struct {
	webhookURL string
	client     *http.Client
	redis      *goredis.Client
	lockTTL    time.Duration
}

type humanReviewAlertPayload struct {
	TaskID           string              `json:"task_id"`
	ContractName     string              `json:"contract_name"`
	ContractType     domain.ContractType `json:"contract_type"`
	Status           domain.TaskStatus   `json:"status"`
	CurrentStage     domain.ReviewStage  `json:"current_stage"`
	Summary          string              `json:"summary"`
	NeedsHumanReview bool                `json:"needs_human_review"`
	PendingQuestions []string            `json:"pending_questions,omitempty"`
	RiskCounts       domain.ReviewCounts `json:"risk_counts"`
	TopRiskItems     []domain.RiskItem   `json:"top_risk_items,omitempty"`
	GeneratedAt      time.Time           `json:"generated_at"`
}

func NewDispatcher(ctx context.Context, webhookURL, redisURL string, lockTTL time.Duration) (*Dispatcher, error) {
	if err := validateWebhookURL(webhookURL); err != nil {
		return nil, err
	}

	options, err := goredis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := goredis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}

	return &Dispatcher{
		webhookURL: webhookURL,
		client: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
		redis:   client,
		lockTTL: lockTTL,
	}, nil
}

func (d *Dispatcher) SendHumanReviewAlert(ctx context.Context, task *domain.ContractReviewTask) (*domain.AlertResult, error) {
	lockKey := fmt.Sprintf("aegis:alert:human-review:%s", task.TaskID)
	acquired, err := d.redis.SetNX(ctx, lockKey, "locked", d.lockTTL).Result()
	if err != nil {
		return nil, fmt.Errorf("alert lock failed: %w", err)
	}

	if !acquired {
		return &domain.AlertResult{
			Status:  "already_sent",
			Message: fmt.Sprintf("人工复核通知已发送，无需重复提醒任务 %s。", task.TaskID),
			SentAt:  time.Now(),
		}, nil
	}

	payload, err := buildPayload(task)
	if err != nil {
		_ = d.redis.Del(ctx, lockKey).Err()
		return nil, err
	}

	body, err := json.Marshal(payload)
	if err != nil {
		_ = d.redis.Del(ctx, lockKey).Err()
		return nil, err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, d.webhookURL, bytes.NewReader(body))
	if err != nil {
		_ = d.redis.Del(ctx, lockKey).Err()
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := d.client.Do(req)
	if err != nil {
		_ = d.redis.Del(ctx, lockKey).Err()
		return nil, fmt.Errorf("alert dispatch failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		responseBody, _ := io.ReadAll(io.LimitReader(resp.Body, 2048))
		_ = d.redis.Del(ctx, lockKey).Err()
		return nil, fmt.Errorf("alert dispatch failed with status %d: %s", resp.StatusCode, string(responseBody))
	}

	return &domain.AlertResult{
		Status:  "sent",
		Message: fmt.Sprintf("人工复核通知已发送至外部通道，任务 %s 等待处理。", task.TaskID),
		SentAt:  time.Now(),
	}, nil
}

func (d *Dispatcher) Close() error {
	return d.redis.Close()
}

func buildPayload(task *domain.ContractReviewTask) (*humanReviewAlertPayload, error) {
	if task.Report == nil {
		return nil, domain.ErrReportNotFound
	}

	topRiskItems := make([]domain.RiskItem, 0, len(task.RiskItems))
	for index, item := range task.RiskItems {
		if index >= 5 {
			break
		}
		topRiskItems = append(topRiskItems, item)
	}

	return &humanReviewAlertPayload{
		TaskID:           task.TaskID,
		ContractName:     task.ContractName,
		ContractType:     task.ContractType,
		Status:           task.Status,
		CurrentStage:     task.CurrentStage,
		Summary:          task.Report.Summary,
		NeedsHumanReview: task.NeedsHumanReview,
		PendingQuestions: append([]string(nil), task.PendingQuestions...),
		RiskCounts:       task.Report.Counts,
		TopRiskItems:     topRiskItems,
		GeneratedAt:      time.Now(),
	}, nil
}

func validateWebhookURL(rawURL string) error {
	parsed, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil {
		return errors.New("webhook url is invalid")
	}
	if strings.EqualFold(parsed.Scheme, "https") {
		return nil
	}
	host := strings.TrimSpace(parsed.Hostname())
	if strings.EqualFold(parsed.Scheme, "http") && isLoopbackHost(host) {
		return nil
	}
	return errors.New("webhook url must use https unless it targets localhost for local testing")
}

func isLoopbackHost(host string) bool {
	if host == "" {
		return false
	}
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}
