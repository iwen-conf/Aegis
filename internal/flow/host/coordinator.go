package host

import (
	"context"
	"errors"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent"
	einohost "github.com/cloudwego/eino/flow/agent/multiagent/host"
	"github.com/cloudwego/eino/schema"
)

type Specialist struct {
	Name        string
	IntendedUse string
	Invokable   compose.Invoke[[]*schema.Message, *schema.Message, agent.AgentOption]
	Streamable  compose.Stream[[]*schema.Message, *schema.Message, agent.AgentOption]
}

type Config struct {
	Name             string
	HostPrompt       string
	ToolCallingModel model.ToolCallingChatModel
	Specialists      []Specialist
}

type Coordinator struct {
	inner *einohost.MultiAgent
}

func NewCoordinator(ctx context.Context, cfg Config) (*Coordinator, error) {
	if cfg.ToolCallingModel == nil {
		return nil, errors.New("host tool-calling model is required")
	}
	if len(cfg.Specialists) == 0 {
		return nil, errors.New("at least one specialist is required")
	}

	specialists := make([]*einohost.Specialist, 0, len(cfg.Specialists))
	for _, specialist := range cfg.Specialists {
		specialists = append(specialists, &einohost.Specialist{
			AgentMeta: einohost.AgentMeta{
				Name:        specialist.Name,
				IntendedUse: specialist.IntendedUse,
			},
			Invokable:  specialist.Invokable,
			Streamable: specialist.Streamable,
		})
	}

	inner, err := einohost.NewMultiAgent(ctx, &einohost.MultiAgentConfig{
		Name: cfg.Name,
		Host: einohost.Host{
			ToolCallingModel: cfg.ToolCallingModel,
			SystemPrompt:     cfg.HostPrompt,
		},
		Specialists: specialists,
	})
	if err != nil {
		return nil, err
	}

	return &Coordinator{inner: inner}, nil
}

func (c *Coordinator) Generate(ctx context.Context, input []*schema.Message, opts ...agent.AgentOption) (*schema.Message, error) {
	return c.inner.Generate(ctx, input, opts...)
}

func (c *Coordinator) Stream(ctx context.Context, input []*schema.Message, opts ...agent.AgentOption) (*schema.StreamReader[*schema.Message], error) {
	return c.inner.Stream(ctx, input, opts...)
}
