package parser

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"

	pdfreader "github.com/ledongthuc/pdf"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

var splitPattern = regexp.MustCompile(`\n\s*\n`)

type TextParser struct{}

func NewTextParser() *TextParser {
	return &TextParser{}
}

func (p *TextParser) Parse(_ context.Context, fileData []byte, sourceName string, requestedType domain.ContractType) (domain.ParseResult, error) {
	text, err := extractText(fileData, sourceName)
	if err != nil {
		return domain.ParseResult{}, err
	}

	text = normalizeText(text)
	if text == "" {
		return domain.ParseResult{}, errors.New("当前文件中没有识别到可审查的文本内容，请确认文件不是扫描件或空白文件。")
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

func extractText(fileData []byte, sourceName string) (string, error) {
	ext := strings.ToLower(filepath.Ext(sourceName))
	switch ext {
	case "", ".txt", ".md":
		return string(fileData), nil
	case ".docx":
		return extractDOCXText(fileData)
	case ".pdf":
		return extractPDFText(fileData)
	default:
		return "", fmt.Errorf("当前文件类型暂不支持，请上传 .txt、.docx 或可复制文本的 .pdf 文件。")
	}
}

func extractDOCXText(fileData []byte) (string, error) {
	reader, err := zip.NewReader(bytes.NewReader(fileData), int64(len(fileData)))
	if err != nil {
		return "", errors.New("无法读取当前 Word 文件，请确认文件完整后再重试。")
	}

	for _, file := range reader.File {
		if file.Name != "word/document.xml" {
			continue
		}

		rc, err := file.Open()
		if err != nil {
			return "", errors.New("无法读取当前 Word 文件的正文内容，请稍后重试。")
		}

		text, parseErr := extractXMLText(rc)
		_ = rc.Close()
		if parseErr != nil {
			return "", errors.New("当前 Word 文件的正文内容无法解析，请确认文件未损坏。")
		}
		return text, nil
	}

	return "", errors.New("当前 Word 文件没有识别到正文内容。")
}

func extractXMLText(reader io.Reader) (string, error) {
	decoder := xml.NewDecoder(reader)
	var builder strings.Builder

	for {
		token, err := decoder.Token()
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return "", err
		}

		switch token := token.(type) {
		case xml.CharData:
			text := strings.TrimSpace(string(token))
			if text != "" {
				if builder.Len() > 0 {
					builder.WriteString(" ")
				}
				builder.WriteString(text)
			}
		case xml.EndElement:
			if token.Name.Local == "p" {
				builder.WriteString("\n")
			}
		}
	}

	return builder.String(), nil
}

func extractPDFText(fileData []byte) (string, error) {
	reader, err := pdfreader.NewReader(bytes.NewReader(fileData), int64(len(fileData)))
	if err != nil {
		return "", errors.New("无法读取当前 PDF 文件，请确认文件完整且未损坏。")
	}

	textReader, err := reader.GetPlainText()
	if err != nil {
		return "", errors.New("当前 PDF 文件中的文本无法提取，请确认它不是扫描图片版。")
	}

	var buffer bytes.Buffer
	if _, err := buffer.ReadFrom(textReader); err != nil {
		return "", errors.New("当前 PDF 文件中的文本无法完整读取，请稍后重试。")
	}

	return buffer.String(), nil
}

func normalizeText(text string) string {
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	cleaned := make([]string, 0, len(lines))
	lastEmpty := false
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			if lastEmpty {
				continue
			}
			cleaned = append(cleaned, "")
			lastEmpty = true
			continue
		}
		cleaned = append(cleaned, trimmed)
		lastEmpty = false
	}
	return strings.TrimSpace(strings.Join(cleaned, "\n"))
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
