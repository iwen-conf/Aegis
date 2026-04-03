package mapping

import (
	"fmt"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

const (
	TaskKey    = "task"
	SourceKey  = "source_name"
	ContentKey = "document_bytes"
)

type SpecialistBinding struct {
	Key   string
	Agent domain.SpecialistAgent
}

var specialistBindings = []SpecialistBinding{
	{Key: "legal", Agent: domain.SpecialistAgentLegal},
	{Key: "finance", Agent: domain.SpecialistAgentFinance},
	{Key: "business", Agent: domain.SpecialistAgentBiz},
}

func StartPayload(task *domain.ContractReviewTask, sourceName string, content []byte) map[string]any {
	return map[string]any{
		TaskKey:    task,
		SourceKey:  sourceName,
		ContentKey: content,
	}
}

func TaskPayload(task *domain.ContractReviewTask) map[string]any {
	return map[string]any{
		TaskKey: task,
	}
}

func SpecialistPayload(agent domain.SpecialistAgent, finding domain.SpecialistFinding) map[string]any {
	return map[string]any{
		SpecialistKey(agent): finding,
	}
}

func Task(payload map[string]any) (*domain.ContractReviewTask, error) {
	value, ok := payload[TaskKey]
	if !ok {
		return nil, fmt.Errorf("missing payload key %q", TaskKey)
	}

	task, ok := value.(*domain.ContractReviewTask)
	if !ok || task == nil {
		return nil, fmt.Errorf("invalid payload key %q", TaskKey)
	}

	return task, nil
}

func SourceName(payload map[string]any) (string, error) {
	value, ok := payload[SourceKey]
	if !ok {
		return "", fmt.Errorf("missing payload key %q", SourceKey)
	}

	name, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("invalid payload key %q", SourceKey)
	}

	return name, nil
}

func Content(payload map[string]any) ([]byte, error) {
	value, ok := payload[ContentKey]
	if !ok {
		return nil, fmt.Errorf("missing payload key %q", ContentKey)
	}

	content, ok := value.([]byte)
	if !ok {
		return nil, fmt.Errorf("invalid payload key %q", ContentKey)
	}

	return content, nil
}

func SpecialistFindings(payload map[string]any) ([]domain.SpecialistFinding, error) {
	findings := make([]domain.SpecialistFinding, 0, len(specialistBindings))
	for _, binding := range specialistBindings {
		value, ok := payload[binding.Key]
		if !ok {
			continue
		}

		finding, ok := value.(domain.SpecialistFinding)
		if !ok {
			return nil, fmt.Errorf("invalid payload key %q", binding.Key)
		}

		findings = append(findings, finding)
	}

	return findings, nil
}

func SpecialistKey(agent domain.SpecialistAgent) string {
	for _, binding := range specialistBindings {
		if binding.Agent == agent {
			return binding.Key
		}
	}
	return string(agent)
}
