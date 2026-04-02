package parser

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

var splitPattern = regexp.MustCompile(`\n\s*\n`)

type TextParser struct{}

func NewTextParser() *TextParser {
	return &TextParser{}
}

func (p *TextParser) Parse(_ context.Context, fileData []byte, _ string, requestedType domain.ContractType) (domain.ParseResult, error) {
	text := strings.TrimSpace(string(fileData))
	if text == "" {
		return domain.ParseResult{}, errors.New("请提供可审查的合同正文")
	}

	contractType := requestedType
	if contractType == domain.ContractTypeUnknown {
		contractType = detectContractType(text)
	}

	rawBlocks := splitPattern.Split(text, -1)
	if len(rawBlocks) == 1 {
		rawBlocks = strings.Split(text, "\n")
	}

	blocks := make(map[string]string)
	index := 0
	for _, raw := range rawBlocks {
		block := strings.TrimSpace(raw)
		if block == "" {
			continue
		}
		index++
		blocks[fmt.Sprintf("clause_%02d", index)] = block
	}

	return domain.ParseResult{
		ContractType: contractType,
		OriginalText: text,
		Blocks:       blocks,
	}, nil
}

func detectContractType(text string) domain.ContractType {
	lowered := strings.ToLower(text)

	switch {
	case strings.Contains(lowered, "保密协议"), strings.Contains(lowered, "nda"):
		return domain.ContractTypeNDA
	case strings.Contains(lowered, "软件开发"), strings.Contains(lowered, "开发服务"), strings.Contains(lowered, "software development"):
		return domain.ContractTypeSoftwareDevelopment
	default:
		return domain.ContractTypeUnknown
	}
}
