package openai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"math/rand"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
	flowreact "gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/flow/react"
	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/ports"
)

type Config struct {
	DefaultProfile           domain.LLMProfile
	AgentProfiles            map[domain.SpecialistAgent]domain.LLMProfile
	Timeout                  time.Duration
	Clauses                  ports.ClauseRetriever
	Precedents               ports.PrecedentRetriever
	Prompts                  PromptSettingsReader
	Fallback                 ports.SpecialistReviewer
	RetryMaxAttempts         int
	RetryBaseDelay           time.Duration
	RetryMaxDelay            time.Duration
	RequestsPerSecond        float64
	ExternalReferenceBaseURL string
	ExternalReferenceTimeout time.Duration
}

type Reviewer struct {
	defaultProfile domain.LLMProfile
	agentProfiles  map[domain.SpecialistAgent]domain.LLMProfile
	timeout        time.Duration
	clauses        ports.ClauseRetriever
	precedents     ports.PrecedentRetriever
	prompts        PromptSettingsReader
	fallback       ports.SpecialistReviewer
	retries        retryPolicy
	limiter        *requestLimiter
	external       *externalReferenceClient
	random         *rand.Rand
	randomMu       sync.Mutex
}

type reviewJSON struct {
	Summary   string `json:"summary"`
	RiskItems []struct {
		Title          string   `json:"title"`
		RiskLevel      string   `json:"risk_level"`
		Description    string   `json:"description"`
		Recommendation string   `json:"recommendation"`
		EvidenceRefs   []string `json:"evidence_refs"`
	} `json:"risk_items"`
}

type retryPolicy struct {
	maxAttempts int
	baseDelay   time.Duration
	maxDelay    time.Duration
}

type requestLimiter struct {
	mu       sync.Mutex
	next     time.Time
	interval time.Duration
}

func NewReviewer(cfg Config) *Reviewer {
	timeout := cfg.Timeout
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	attempts := cfg.RetryMaxAttempts
	if attempts <= 0 {
		attempts = 3
	}

	baseDelay := cfg.RetryBaseDelay
	if baseDelay <= 0 {
		baseDelay = 750 * time.Millisecond
	}

	maxDelay := cfg.RetryMaxDelay
	if maxDelay <= 0 {
		maxDelay = 6 * time.Second
	}

	requestsPerSecond := cfg.RequestsPerSecond
	if requestsPerSecond <= 0 {
		requestsPerSecond = 1.5
	}

	return &Reviewer{
		defaultProfile: domain.NormalizeLLMProfile(cfg.DefaultProfile),
		agentProfiles:  domain.NormalizeLLMAgentProfiles(cfg.AgentProfiles),
		timeout:        timeout,
		clauses:        cfg.Clauses,
		precedents:     cfg.Precedents,
		prompts:        cfg.Prompts,
		fallback:       cfg.Fallback,
		retries: retryPolicy{
			maxAttempts: attempts,
			baseDelay:   baseDelay,
			maxDelay:    maxDelay,
		},
		limiter: &requestLimiter{
			interval: time.Duration(float64(time.Second) / requestsPerSecond),
		},
		external: newExternalReferenceClient(cfg.ExternalReferenceBaseURL, cfg.ExternalReferenceTimeout),
		random:   rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

func (r *Reviewer) Review(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent) (domain.SpecialistFinding, error) {
	effectiveProfile := r.profileForAgent(agent)
	if domain.NormalizeLLMProvider(effectiveProfile.Provider) == domain.LLMProviderRulebased {
		if r.fallback == nil {
			return domain.SpecialistFinding{}, errors.New("当前模型能力暂时不可用，请稍后重试。")
		}
		return r.fallback.Review(ctx, task, agent)
	}

	promptProfile, err := loadPromptProfile(ctx, r.prompts, agent)
	if err != nil {
		return r.degrade(ctx, task, agent, fmt.Errorf("load prompt profile: %w", err))
	}

	clauseSnippets, err := r.clauses.RetrieveClauses(ctx, task, agent)
	if err != nil {
		return r.degrade(ctx, task, agent, fmt.Errorf("retrieve clauses: %w", err))
	}
	precedentSnippets, err := r.precedents.RetrievePrecedents(ctx, task, agent)
	if err != nil {
		return r.degrade(ctx, task, agent, fmt.Errorf("retrieve precedents: %w", err))
	}

	run := func() (domain.SpecialistFinding, error) {
		return r.reviewOnce(ctx, task, agent, promptProfile, clauseSnippets, precedentSnippets)
	}

	finding, err := r.runWithRetry(ctx, run)
	if err != nil {
		return r.degrade(ctx, task, agent, err)
	}

	if strings.TrimSpace(finding.Summary) == "" {
		finding.Summary = "已完成专业审查。"
	}

	return finding, nil
}

func (r *Reviewer) reviewOnce(
	ctx context.Context,
	task *domain.ContractReviewTask,
	agent domain.SpecialistAgent,
	profile domain.PromptProfile,
	clauseSnippets []domain.KnowledgeSnippet,
	precedentSnippets []domain.KnowledgeSnippet,
) (domain.SpecialistFinding, error) {
	if err := r.limiter.Wait(ctx); err != nil {
		return domain.SpecialistFinding{}, err
	}

	effectiveProfile := r.profileForAgent(agent)
	if strings.TrimSpace(effectiveProfile.Model) == "" {
		return domain.SpecialistFinding{}, errors.New("当前专家尚未绑定模型，请先完善模型设置。")
	}

	model, err := flowreact.NewToolCallingModel(ctx, effectiveProfile, r.timeout)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}

	knowledgeTool, err := newKnowledgeLookupTool(profile, agent, clauseSnippets, precedentSnippets)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}
	externalTool, err := newExternalLookupTool(r.external)
	if err != nil {
		return domain.SpecialistFinding{}, err
	}

	tools := []tool.BaseTool{knowledgeTool}
	if profile.RequireExternalLookup || r.external != nil {
		tools = append(tools, externalTool)
	}

	agentRunner, err := flowreact.NewAgent(ctx, flowreact.Config{
		Name:             string(agent) + "_specialist",
		IntendedUse:      profile.Label,
		Instructions:     buildAgentInstructions(profile),
		ToolCallingModel: model,
		Tools:            tools,
		MaxStep:          8,
	})
	if err != nil {
		return domain.SpecialistFinding{}, err
	}

	message, err := agentRunner.Generate(ctx, []*schema.Message{
		schema.UserMessage(buildReviewRequest(task, agent, profile)),
	})
	if err != nil {
		return domain.SpecialistFinding{}, err
	}
	if message == nil || strings.TrimSpace(message.Content) == "" {
		return domain.SpecialistFinding{}, errors.New("llm review response did not include content")
	}

	return parseReviewMessage(agent, message.Content)
}

func (r *Reviewer) profileForAgent(agent domain.SpecialistAgent) domain.LLMProfile {
	return domain.ResolveLLMProfile(r.defaultProfile, r.agentProfiles, agent)
}

func (r *Reviewer) runWithRetry(ctx context.Context, fn func() (domain.SpecialistFinding, error)) (domain.SpecialistFinding, error) {
	var lastErr error
	for attempt := 1; attempt <= r.retries.maxAttempts; attempt++ {
		finding, err := fn()
		if err == nil {
			return finding, nil
		}
		lastErr = err
		if attempt == r.retries.maxAttempts || !isRetryableError(err) {
			break
		}
		if waitErr := sleepWithContext(ctx, r.backoffDelay(attempt)); waitErr != nil {
			return domain.SpecialistFinding{}, waitErr
		}
	}
	return domain.SpecialistFinding{}, lastErr
}

func (r *Reviewer) degrade(ctx context.Context, task *domain.ContractReviewTask, agent domain.SpecialistAgent, cause error) (domain.SpecialistFinding, error) {
	reason := degradeReason(cause)
	if r.fallback != nil {
		finding, err := r.fallback.Review(ctx, task, agent)
		if err == nil {
			return applyDegradedFallback(agent, finding, reason), nil
		}
		reason = degradeReason(errors.Join(cause, err))
	}

	return domain.SpecialistFinding{
		Agent:             agent,
		Summary:           "外部专业审查暂时未完成，系统已保留人工复核标记。",
		Degraded:          true,
		DegradationReason: reason,
		RiskItems: []domain.RiskItem{
			degradedRiskItem(agent, reason),
		},
	}, nil
}

func applyDegradedFallback(agent domain.SpecialistAgent, finding domain.SpecialistFinding, reason string) domain.SpecialistFinding {
	finding.Agent = agent
	finding.Degraded = true
	finding.DegradationReason = reason
	if strings.TrimSpace(finding.Summary) == "" {
		finding.Summary = "已切换为基础复核结果。"
	}
	finding.Summary = "外部专业审查暂时未完成，系统已自动切换为基础复核。"
	finding.RiskItems = append([]domain.RiskItem{degradedRiskItem(agent, reason)}, finding.RiskItems...)
	return finding
}

func degradedRiskItem(agent domain.SpecialistAgent, reason string) domain.RiskItem {
	return domain.RiskItem{
		ID:             fmt.Sprintf("degraded_%s_%d", agent, time.Now().UnixNano()),
		RiskLevel:      domain.RiskLevelHigh,
		Title:          domain.PromptLabel(agent) + "需要人工复核",
		Description:    "本轮外部专业审查未能稳定完成，系统已自动切换为基础复核结果。",
		Recommendation: "请由人工复核该领域结论后再决定是否继续推进签署。",
		SourceAgent:    domain.SpecialistAgentSystem,
		EvidenceRefs:   []string{reason},
		CreatedAt:      time.Now(),
	}
}

func parseReviewMessage(agent domain.SpecialistAgent, content string) (domain.SpecialistFinding, error) {
	trimmed := strings.TrimSpace(content)
	trimmed = strings.TrimPrefix(trimmed, "```json")
	trimmed = strings.TrimPrefix(trimmed, "```")
	trimmed = strings.TrimSuffix(trimmed, "```")
	trimmed = strings.TrimSpace(trimmed)

	start := strings.Index(trimmed, "{")
	end := strings.LastIndex(trimmed, "}")
	if start >= 0 && end >= start {
		trimmed = trimmed[start : end+1]
	}

	var output reviewJSON
	if err := json.Unmarshal([]byte(trimmed), &output); err != nil {
		return domain.SpecialistFinding{}, err
	}

	finding := domain.SpecialistFinding{
		Agent:   agent,
		Summary: strings.TrimSpace(output.Summary),
	}
	for _, item := range output.RiskItems {
		finding.RiskItems = append(finding.RiskItems, domain.RiskItem{
			ID:             fmt.Sprintf("%s_%d", strings.ReplaceAll(strings.ToLower(item.Title), " ", "_"), time.Now().UnixNano()),
			RiskLevel:      domain.RiskLevel(strings.TrimSpace(strings.ToLower(item.RiskLevel))),
			Title:          strings.TrimSpace(item.Title),
			Description:    strings.TrimSpace(item.Description),
			Recommendation: strings.TrimSpace(item.Recommendation),
			SourceAgent:    agent,
			EvidenceRefs:   append([]string(nil), item.EvidenceRefs...),
			CreatedAt:      time.Now(),
		})
	}

	return finding, nil
}

func (r *Reviewer) backoffDelay(attempt int) time.Duration {
	power := math.Pow(2, float64(attempt-1))
	delay := time.Duration(float64(r.retries.baseDelay) * power)
	if delay > r.retries.maxDelay {
		delay = r.retries.maxDelay
	}

	r.randomMu.Lock()
	jitter := time.Duration(r.random.Int63n(int64(max(1*time.Millisecond, delay/4))))
	r.randomMu.Unlock()

	return delay + jitter
}

func (l *requestLimiter) Wait(ctx context.Context) error {
	if l == nil || l.interval <= 0 {
		return nil
	}

	l.mu.Lock()
	now := time.Now()
	waitUntil := l.next
	if waitUntil.Before(now) {
		waitUntil = now
	}
	l.next = waitUntil.Add(l.interval)
	l.mu.Unlock()

	waitFor := time.Until(waitUntil)
	if waitFor <= 0 {
		return nil
	}

	timer := time.NewTimer(waitFor)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func sleepWithContext(ctx context.Context, delay time.Duration) error {
	if delay <= 0 {
		return nil
	}

	timer := time.NewTimer(delay)
	defer timer.Stop()

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

func isRetryableError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, context.Canceled) {
		return false
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return true
	}

	var netErr net.Error
	if errors.As(err, &netErr) {
		return netErr.Timeout()
	}

	message := strings.ToLower(err.Error())
	for _, marker := range []string{
		"timeout",
		"temporarily unavailable",
		"too many requests",
		"429",
		"500",
		"502",
		"503",
		"504",
		"eof",
		"connection reset",
		"connection refused",
	} {
		if strings.Contains(message, marker) {
			return true
		}
	}

	return false
}

func degradeReason(err error) string {
	if err == nil {
		return "外部专业审查服务暂时不可用。"
	}

	lowered := strings.ToLower(err.Error())
	switch {
	case strings.Contains(lowered, "timeout"), strings.Contains(lowered, "deadline"):
		return "外部专业审查服务响应超时。"
	case strings.Contains(lowered, "too many requests"), strings.Contains(lowered, "429"):
		return "外部专业审查服务当前请求过多。"
	default:
		return "外部专业审查服务暂时不可用。"
	}
}

func max(a, b time.Duration) time.Duration {
	if a > b {
		return a
	}
	return b
}
