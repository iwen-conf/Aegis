package react

import (
	"context"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/flow/agent"
	einoreact "github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type Config struct {
	Name             string
	IntendedUse      string
	Instructions     string
	ToolCallingModel model.ToolCallingChatModel
	Tools            []tool.BaseTool
	MaxStep          int
}

type Agent struct {
	name         string
	intendedUse  string
	instructions string
	tools        []tool.BaseTool
	inner        *einoreact.Agent
}

func NewAgent(ctx context.Context, cfg Config) (*Agent, error) {
	inner, err := einoreact.NewAgent(ctx, &einoreact.AgentConfig{
		ToolCallingModel: cfg.ToolCallingModel,
		MaxStep:          cfg.maxStep(),
		GraphName:        cfg.graphName(),
		ModelNodeName:    cfg.modelNodeName(),
		ToolsNodeName:    cfg.toolsNodeName(),
	})
	if err != nil {
		return nil, err
	}

	return &Agent{
		name:         cfg.Name,
		intendedUse:  cfg.IntendedUse,
		instructions: cfg.Instructions,
		tools:        append([]tool.BaseTool(nil), cfg.Tools...),
		inner:        inner,
	}, nil
}

func (a *Agent) Name() string {
	return a.name
}

func (a *Agent) IntendedUse() string {
	return a.intendedUse
}

func (a *Agent) Generate(ctx context.Context, input []*schema.Message, opts ...agent.AgentOption) (*schema.Message, error) {
	runInput, toolOptions, err := a.prepareRun(ctx, input)
	if err != nil {
		return nil, err
	}
	return a.inner.Generate(ctx, runInput, append(toolOptions, opts...)...)
}

func (a *Agent) Stream(ctx context.Context, input []*schema.Message, opts ...agent.AgentOption) (*schema.StreamReader[*schema.Message], error) {
	runInput, toolOptions, err := a.prepareRun(ctx, input)
	if err != nil {
		return nil, err
	}
	return a.inner.Stream(ctx, runInput, append(toolOptions, opts...)...)
}

func (a *Agent) prepareRun(ctx context.Context, input []*schema.Message) ([]*schema.Message, []agent.AgentOption, error) {
	runInput := prependInstructions(a.instructions, input)
	if len(a.tools) == 0 {
		return runInput, nil, nil
	}

	toolOptions, err := einoreact.WithTools(ctx, a.tools...)
	if err != nil {
		return nil, nil, err
	}
	return runInput, toolOptions, nil
}

func prependInstructions(instructions string, input []*schema.Message) []*schema.Message {
	if instructions == "" {
		return input
	}

	result := make([]*schema.Message, 0, len(input)+1)
	result = append(result, schema.SystemMessage(instructions))
	result = append(result, input...)
	return result
}

func (c Config) maxStep() int {
	if c.MaxStep > 0 {
		return c.MaxStep
	}
	return 8
}

func (c Config) graphName() string {
	if c.Name == "" {
		return "aegis_react_agent"
	}
	return c.Name + "_graph"
}

func (c Config) modelNodeName() string {
	if c.Name == "" {
		return "AegisReActModel"
	}
	return c.Name + "_model"
}

func (c Config) toolsNodeName() string {
	if c.Name == "" {
		return "AegisReActTools"
	}
	return c.Name + "_tools"
}
