package react

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const anthropicVersion = "2023-06-01"
const defaultNativeMaxTokens = 4096

type nativeToolCallingModel struct {
	profile domain.LLMProfile
	timeout time.Duration
	tools   []*schema.ToolInfo
}

func newNativeToolCallingModel(profile domain.LLMProfile, timeout time.Duration) (model.ToolCallingChatModel, error) {
	normalized := domain.NormalizeLLMProfile(profile)
	if strings.TrimSpace(normalized.APIKey) == "" {
		return nil, errors.New("llm api key is required")
	}
	if strings.TrimSpace(normalized.Model) == "" {
		return nil, errors.New("llm model name is required")
	}
	if timeout <= 0 {
		timeout = 30 * time.Second
	}

	return &nativeToolCallingModel{
		profile: normalized,
		timeout: timeout,
	}, nil
}

func (m *nativeToolCallingModel) WithTools(tools []*schema.ToolInfo) (model.ToolCallingChatModel, error) {
	cloned := *m
	cloned.tools = append([]*schema.ToolInfo(nil), tools...)
	return &cloned, nil
}

func (m *nativeToolCallingModel) Generate(ctx context.Context, input []*schema.Message, _ ...model.Option) (*schema.Message, error) {
	switch domain.NormalizeLLMProvider(m.profile.Provider) {
	case domain.LLMProviderAnthropic:
		return m.generateAnthropic(ctx, input)
	case domain.LLMProviderGemini:
		return m.generateGemini(ctx, input)
	default:
		return nil, errors.New("unsupported native llm provider")
	}
}

func (m *nativeToolCallingModel) Stream(ctx context.Context, input []*schema.Message, opts ...model.Option) (*schema.StreamReader[*schema.Message], error) {
	msg, err := m.Generate(ctx, input, opts...)
	sr, sw := schema.Pipe[*schema.Message](1)
	go func() {
		defer sw.Close()
		if err != nil {
			sw.Send(nil, err)
			return
		}
		sw.Send(msg, nil)
	}()
	return sr, nil
}

func ListNativeModels(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) ([]domain.LLMModelOption, error) {
	switch domain.NormalizeLLMProvider(profile.Provider) {
	case domain.LLMProviderAnthropic:
		return listAnthropicModels(ctx, profile, timeout)
	case domain.LLMProviderGemini:
		return listGeminiModels(ctx, profile, timeout)
	default:
		return nil, errors.New("unsupported native llm provider")
	}
}

type anthropicRequest struct {
	Model     string             `json:"model"`
	MaxTokens int                `json:"max_tokens"`
	System    string             `json:"system,omitempty"`
	Messages  []anthropicMessage `json:"messages"`
	Tools     []anthropicTool    `json:"tools,omitempty"`
}

type anthropicMessage struct {
	Role    string           `json:"role"`
	Content []anthropicBlock `json:"content"`
}

type anthropicBlock struct {
	Type      string `json:"type"`
	Text      string `json:"text,omitempty"`
	ID        string `json:"id,omitempty"`
	Name      string `json:"name,omitempty"`
	Input     any    `json:"input,omitempty"`
	ToolUseID string `json:"tool_use_id,omitempty"`
	Content   any    `json:"content,omitempty"`
	IsError   bool   `json:"is_error,omitempty"`
}

type anthropicTool struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	InputSchema any    `json:"input_schema,omitempty"`
}

type anthropicResponse struct {
	Content []anthropicBlock `json:"content"`
}

func (m *nativeToolCallingModel) generateAnthropic(ctx context.Context, input []*schema.Message) (*schema.Message, error) {
	system, messages, err := toAnthropicMessages(input)
	if err != nil {
		return nil, err
	}

	tools, err := toAnthropicTools(m.tools)
	if err != nil {
		return nil, err
	}

	requestBody := anthropicRequest{
		Model:     m.profile.Model,
		MaxTokens: defaultNativeMaxTokens,
		System:    system,
		Messages:  messages,
		Tools:     tools,
	}

	var response anthropicResponse
	if err := doJSONRequest(ctx, m.timeout, http.MethodPost, strings.TrimRight(m.profile.BaseURL, "/")+"/messages", m.profile.Provider, m.profile.APIKey, requestBody, &response); err != nil {
		return nil, err
	}

	return anthropicResponseToMessage(response), nil
}

func toAnthropicMessages(input []*schema.Message) (string, []anthropicMessage, error) {
	systemParts := make([]string, 0, len(input))
	messages := make([]anthropicMessage, 0, len(input))

	for _, message := range input {
		if message == nil {
			continue
		}

		switch message.Role {
		case schema.System:
			if strings.TrimSpace(message.Content) != "" {
				systemParts = append(systemParts, strings.TrimSpace(message.Content))
			}
		case schema.User:
			messages = append(messages, anthropicMessage{
				Role:    "user",
				Content: []anthropicBlock{{Type: "text", Text: message.Content}},
			})
		case schema.Assistant:
			blocks := make([]anthropicBlock, 0, len(message.ToolCalls)+1)
			if strings.TrimSpace(message.Content) != "" {
				blocks = append(blocks, anthropicBlock{Type: "text", Text: message.Content})
			}
			for _, toolCall := range message.ToolCalls {
				blocks = append(blocks, anthropicBlock{
					Type:  "tool_use",
					ID:    toolCall.ID,
					Name:  toolCall.Function.Name,
					Input: jsonStringToValue(toolCall.Function.Arguments),
				})
			}
			if len(blocks) > 0 {
				messages = append(messages, anthropicMessage{Role: "assistant", Content: blocks})
			}
		case schema.Tool:
			messages = append(messages, anthropicMessage{
				Role: "user",
				Content: []anthropicBlock{{
					Type:      "tool_result",
					ToolUseID: message.ToolCallID,
					Content:   message.Content,
				}},
			})
		default:
			return "", nil, fmt.Errorf("unsupported anthropic message role: %s", message.Role)
		}
	}

	return strings.Join(systemParts, "\n\n"), messages, nil
}

func toAnthropicTools(tools []*schema.ToolInfo) ([]anthropicTool, error) {
	if len(tools) == 0 {
		return nil, nil
	}

	result := make([]anthropicTool, 0, len(tools))
	for _, toolInfo := range tools {
		if toolInfo == nil {
			continue
		}
		inputSchema, err := toolSchemaValue(toolInfo)
		if err != nil {
			return nil, err
		}
		result = append(result, anthropicTool{
			Name:        toolInfo.Name,
			Description: toolInfo.Desc,
			InputSchema: inputSchema,
		})
	}
	return result, nil
}

func anthropicResponseToMessage(response anthropicResponse) *schema.Message {
	var textParts []string
	toolCalls := make([]schema.ToolCall, 0)
	for index, block := range response.Content {
		switch block.Type {
		case "text":
			if strings.TrimSpace(block.Text) != "" {
				textParts = append(textParts, block.Text)
			}
		case "tool_use":
			currentIndex := index
			toolCalls = append(toolCalls, schema.ToolCall{
				Index: &currentIndex,
				ID:    block.ID,
				Type:  "function",
				Function: schema.FunctionCall{
					Name:      block.Name,
					Arguments: mustJSON(block.Input),
				},
			})
		}
	}
	return schema.AssistantMessage(strings.Join(textParts, "\n"), toolCalls)
}

type anthropicModelsResponse struct {
	Data []struct {
		ID string `json:"id"`
	} `json:"data"`
}

func listAnthropicModels(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) ([]domain.LLMModelOption, error) {
	var response anthropicModelsResponse
	if err := doJSONRequest(ctx, timeout, http.MethodGet, strings.TrimRight(profile.BaseURL, "/")+"/models", profile.Provider, profile.APIKey, nil, &response); err != nil {
		return nil, err
	}

	options := make([]domain.LLMModelOption, 0, len(response.Data))
	for _, item := range response.Data {
		if id := strings.TrimSpace(item.ID); id != "" {
			options = append(options, domain.LLMModelOption{ID: id})
		}
	}
	sort.SliceStable(options, func(i, j int) bool { return options[i].ID < options[j].ID })
	return options, nil
}

type geminiGenerateRequest struct {
	SystemInstruction *geminiContent  `json:"systemInstruction,omitempty"`
	Contents          []geminiContent `json:"contents"`
	Tools             []geminiTool    `json:"tools,omitempty"`
}

type geminiContent struct {
	Role  string       `json:"role,omitempty"`
	Parts []geminiPart `json:"parts"`
}

type geminiPart struct {
	Text             string                  `json:"text,omitempty"`
	FunctionCall     *geminiFunctionCall     `json:"functionCall,omitempty"`
	FunctionResponse *geminiFunctionResponse `json:"functionResponse,omitempty"`
}

type geminiFunctionCall struct {
	ID   string `json:"id,omitempty"`
	Name string `json:"name"`
	Args any    `json:"args,omitempty"`
}

type geminiFunctionResponse struct {
	ID       string         `json:"id,omitempty"`
	Name     string         `json:"name"`
	Response map[string]any `json:"response,omitempty"`
}

type geminiTool struct {
	FunctionDeclarations []geminiFunctionDeclaration `json:"functionDeclarations,omitempty"`
}

type geminiFunctionDeclaration struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Parameters  any    `json:"parameters,omitempty"`
}

type geminiGenerateResponse struct {
	Candidates []struct {
		Content geminiContent `json:"content"`
	} `json:"candidates"`
}

func (m *nativeToolCallingModel) generateGemini(ctx context.Context, input []*schema.Message) (*schema.Message, error) {
	requestBody, err := toGeminiRequest(input, m.tools)
	if err != nil {
		return nil, err
	}

	endpoint := strings.TrimRight(m.profile.BaseURL, "/") + "/models/" + url.PathEscape(m.profile.Model) + ":generateContent"
	var response geminiGenerateResponse
	if err := doJSONRequest(ctx, m.timeout, http.MethodPost, endpoint, m.profile.Provider, m.profile.APIKey, requestBody, &response); err != nil {
		return nil, err
	}
	if len(response.Candidates) == 0 {
		return nil, errors.New("gemini response did not include candidates")
	}

	return geminiContentToMessage(response.Candidates[0].Content), nil
}

func toGeminiRequest(input []*schema.Message, tools []*schema.ToolInfo) (geminiGenerateRequest, error) {
	request := geminiGenerateRequest{
		Contents: make([]geminiContent, 0, len(input)),
	}

	systemParts := make([]string, 0, len(input))
	for _, message := range input {
		if message == nil {
			continue
		}

		switch message.Role {
		case schema.System:
			if strings.TrimSpace(message.Content) != "" {
				systemParts = append(systemParts, strings.TrimSpace(message.Content))
			}
		case schema.User:
			request.Contents = append(request.Contents, geminiContent{
				Role:  "user",
				Parts: []geminiPart{{Text: message.Content}},
			})
		case schema.Assistant:
			parts := make([]geminiPart, 0, len(message.ToolCalls)+1)
			if strings.TrimSpace(message.Content) != "" {
				parts = append(parts, geminiPart{Text: message.Content})
			}
			for _, toolCall := range message.ToolCalls {
				parts = append(parts, geminiPart{
					FunctionCall: &geminiFunctionCall{
						ID:   toolCall.ID,
						Name: toolCall.Function.Name,
						Args: jsonStringToValue(toolCall.Function.Arguments),
					},
				})
			}
			if len(parts) > 0 {
				request.Contents = append(request.Contents, geminiContent{Role: "model", Parts: parts})
			}
		case schema.Tool:
			request.Contents = append(request.Contents, geminiContent{
				Role: "user",
				Parts: []geminiPart{{
					FunctionResponse: &geminiFunctionResponse{
						ID:   message.ToolCallID,
						Name: message.ToolName,
						Response: map[string]any{
							"result": jsonStringToValue(message.Content),
						},
					},
				}},
			})
		default:
			return geminiGenerateRequest{}, fmt.Errorf("unsupported gemini message role: %s", message.Role)
		}
	}

	if len(systemParts) > 0 {
		request.SystemInstruction = &geminiContent{
			Parts: []geminiPart{{Text: strings.Join(systemParts, "\n\n")}},
		}
	}

	if len(tools) > 0 {
		declarations := make([]geminiFunctionDeclaration, 0, len(tools))
		for _, toolInfo := range tools {
			if toolInfo == nil {
				continue
			}
			parameters, err := toolSchemaValue(toolInfo)
			if err != nil {
				return geminiGenerateRequest{}, err
			}
			declarations = append(declarations, geminiFunctionDeclaration{
				Name:        toolInfo.Name,
				Description: toolInfo.Desc,
				Parameters:  parameters,
			})
		}
		if len(declarations) > 0 {
			request.Tools = []geminiTool{{FunctionDeclarations: declarations}}
		}
	}

	return request, nil
}

func geminiContentToMessage(content geminiContent) *schema.Message {
	textParts := make([]string, 0, len(content.Parts))
	toolCalls := make([]schema.ToolCall, 0)
	for index, part := range content.Parts {
		if strings.TrimSpace(part.Text) != "" {
			textParts = append(textParts, part.Text)
		}
		if part.FunctionCall != nil {
			currentIndex := index
			toolCalls = append(toolCalls, schema.ToolCall{
				Index: &currentIndex,
				ID:    strings.TrimSpace(part.FunctionCall.ID),
				Type:  "function",
				Function: schema.FunctionCall{
					Name:      part.FunctionCall.Name,
					Arguments: mustJSON(part.FunctionCall.Args),
				},
			})
		}
	}

	for index := range toolCalls {
		if toolCalls[index].ID == "" {
			toolCalls[index].ID = fmt.Sprintf("%s_call_%d", toolCalls[index].Function.Name, index+1)
		}
	}

	return schema.AssistantMessage(strings.Join(textParts, "\n"), toolCalls)
}

type geminiModelsResponse struct {
	Models []struct {
		Name                       string   `json:"name"`
		BaseModelID                string   `json:"baseModelId"`
		SupportedGenerationMethods []string `json:"supportedGenerationMethods"`
	} `json:"models"`
}

func listGeminiModels(ctx context.Context, profile domain.LLMProfile, timeout time.Duration) ([]domain.LLMModelOption, error) {
	var response geminiModelsResponse
	if err := doJSONRequest(ctx, timeout, http.MethodGet, strings.TrimRight(profile.BaseURL, "/")+"/models", profile.Provider, profile.APIKey, nil, &response); err != nil {
		return nil, err
	}

	options := make([]domain.LLMModelOption, 0, len(response.Models))
	for _, item := range response.Models {
		if len(item.SupportedGenerationMethods) > 0 && !containsString(item.SupportedGenerationMethods, "generateContent") {
			continue
		}
		id := strings.TrimSpace(item.BaseModelID)
		if id == "" {
			id = strings.TrimPrefix(strings.TrimSpace(item.Name), "models/")
		}
		if id == "" {
			continue
		}
		options = append(options, domain.LLMModelOption{ID: id})
	}
	sort.SliceStable(options, func(i, j int) bool { return options[i].ID < options[j].ID })
	return options, nil
}

func doJSONRequest(ctx context.Context, timeout time.Duration, method string, endpoint string, provider string, apiKey string, requestBody any, responseBody any) error {
	var body io.Reader
	if requestBody != nil {
		payload, err := json.Marshal(requestBody)
		if err != nil {
			return err
		}
		body = bytes.NewReader(payload)
	}

	request, err := http.NewRequestWithContext(ctx, method, endpoint, body)
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	applyProviderHeaders(request, provider, apiKey)

	clientTimeout := timeout
	if clientTimeout <= 0 {
		clientTimeout = 30 * time.Second
	}

	response, err := (&http.Client{Timeout: clientTimeout}).Do(request)
	if err != nil {
		return fmt.Errorf("%s暂时无法连接，请检查服务地址和网络后重试。", providerServiceLabel(provider))
	}
	defer response.Body.Close()

	data, err := io.ReadAll(io.LimitReader(response.Body, 1<<20))
	if err != nil {
		return err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		return formatProviderAPIStatusError(provider, response.StatusCode, data)
	}
	if responseBody == nil || len(data) == 0 {
		return nil
	}
	return json.Unmarshal(data, responseBody)
}

func applyProviderHeaders(request *http.Request, provider string, apiKey string) {
	switch domain.NormalizeLLMProvider(provider) {
	case domain.LLMProviderAnthropic:
		request.Header.Set("x-api-key", strings.TrimSpace(apiKey))
		request.Header.Set("anthropic-version", anthropicVersion)
	case domain.LLMProviderGemini:
		request.Header.Set("x-goog-api-key", strings.TrimSpace(apiKey))
	default:
		request.Header.Set("Authorization", "Bearer "+strings.TrimSpace(apiKey))
	}
}

func providerServiceLabel(provider string) string {
	switch domain.NormalizeLLMProvider(provider) {
	case domain.LLMProviderAnthropic:
		return "Anthropic 服务"
	case domain.LLMProviderGemini:
		return "Gemini 服务"
	case domain.LLMProviderXAI:
		return "xAI 服务"
	case domain.LLMProviderOpenAICompatible:
		return "模型服务"
	default:
		return "模型服务"
	}
}

func formatProviderAPIStatusError(provider string, statusCode int, body []byte) error {
	label := providerServiceLabel(provider)
	if message := extractProviderErrorMessage(body); message != "" {
		return fmt.Errorf("%s返回错误：%s", label, message)
	}
	return fmt.Errorf("%s返回了 %d 状态，请检查访问权限和请求配置后重试。", label, statusCode)
}

func extractProviderErrorMessage(body []byte) string {
	trimmed := strings.TrimSpace(string(body))
	if trimmed == "" {
		return ""
	}

	var parsed any
	if err := json.Unmarshal(body, &parsed); err != nil {
		return sanitizeProviderErrorMessage(trimmed)
	}

	if message := findProviderErrorMessage(parsed, 0); message != "" {
		return sanitizeProviderErrorMessage(message)
	}

	return sanitizeProviderErrorMessage(trimmed)
}

func findProviderErrorMessage(value any, depth int) string {
	if depth > 6 || value == nil {
		return ""
	}

	switch typed := value.(type) {
	case string:
		return strings.TrimSpace(typed)
	case map[string]any:
		for _, key := range []string{"message", "error_msg", "detail", "description"} {
			if message := findProviderErrorMessage(typed[key], depth+1); message != "" {
				return message
			}
		}
		for _, key := range []string{"error", "details"} {
			if message := findProviderErrorMessage(typed[key], depth+1); message != "" {
				return message
			}
		}
		for _, child := range typed {
			if message := findProviderErrorMessage(child, depth+1); message != "" {
				return message
			}
		}
	case []any:
		parts := make([]string, 0, len(typed))
		for _, item := range typed {
			if message := findProviderErrorMessage(item, depth+1); message != "" {
				parts = append(parts, message)
			}
		}
		if len(parts) > 0 {
			return strings.Join(parts, "；")
		}
	}

	return ""
}

func sanitizeProviderErrorMessage(message string) string {
	trimmed := strings.TrimSpace(message)
	trimmed = strings.ReplaceAll(trimmed, "\n", " ")
	trimmed = strings.Join(strings.Fields(trimmed), " ")
	return trimmed
}

func toolSchemaValue(toolInfo *schema.ToolInfo) (any, error) {
	if toolInfo == nil || toolInfo.ParamsOneOf == nil {
		return map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}, nil
	}

	jsonSchema, err := toolInfo.ToJSONSchema()
	if err != nil {
		return nil, err
	}
	if jsonSchema == nil {
		return map[string]any{
			"type":       "object",
			"properties": map[string]any{},
		}, nil
	}

	data, err := json.Marshal(jsonSchema)
	if err != nil {
		return nil, err
	}

	var value any
	if err := json.Unmarshal(data, &value); err != nil {
		return nil, err
	}
	return value, nil
}

func jsonStringToValue(raw string) any {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return map[string]any{}
	}

	var value any
	if err := json.Unmarshal([]byte(trimmed), &value); err != nil {
		return raw
	}
	return value
}

func mustJSON(value any) string {
	if value == nil {
		return "{}"
	}
	data, err := json.Marshal(value)
	if err != nil {
		return "{}"
	}
	return string(data)
}

func containsString(items []string, target string) bool {
	for _, item := range items {
		if strings.EqualFold(strings.TrimSpace(item), target) {
			return true
		}
	}
	return false
}
