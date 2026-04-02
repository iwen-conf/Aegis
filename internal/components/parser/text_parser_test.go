package parser

import (
	"archive/zip"
	"bytes"
	"context"
	"testing"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestParseTXT(t *testing.T) {
	parser := NewTextParser()

	result, err := parser.Parse(context.Background(), []byte("甲方：甲公司\n乙方：乙公司\n\n软件开发服务合同"), "contract.txt", domain.ContractTypeUnknown)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if result.ContractType != domain.ContractTypeSoftwareDevelopment {
		t.Fatalf("expected software development contract type, got %s", result.ContractType)
	}
	if len(result.Blocks) == 0 {
		t.Fatal("expected parsed blocks")
	}
}

func TestParseDOCX(t *testing.T) {
	parser := NewTextParser()
	docxBytes := buildDOCX(t, `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>甲方：甲公司</w:t></w:r></w:p><w:p><w:r><w:t>乙方：乙公司</w:t></w:r></w:p><w:p><w:r><w:t>保密协议</w:t></w:r></w:p></w:body></w:document>`)

	result, err := parser.Parse(context.Background(), docxBytes, "nda.docx", domain.ContractTypeUnknown)
	if err != nil {
		t.Fatalf("Parse returned error: %v", err)
	}

	if result.ContractType != domain.ContractTypeNDA {
		t.Fatalf("expected nda contract type, got %s", result.ContractType)
	}
	if result.OriginalText == "" {
		t.Fatal("expected extracted docx text")
	}
}

func TestParseInvalidPDFReturnsFriendlyError(t *testing.T) {
	parser := NewTextParser()

	_, err := parser.Parse(context.Background(), []byte("not a pdf"), "contract.pdf", domain.ContractTypeUnknown)
	if err == nil {
		t.Fatal("expected parse error for invalid pdf")
	}
}

func buildDOCX(t *testing.T, documentXML string) []byte {
	t.Helper()

	var buffer bytes.Buffer
	writer := zip.NewWriter(&buffer)

	files := map[string]string{
		"[Content_Types].xml": `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Default Extension="xml" ContentType="application/xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"_rels/.rels":         `<?xml version="1.0" encoding="UTF-8" standalone="yes"?><Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument" Target="word/document.xml"/></Relationships>`,
		"word/document.xml":   documentXML,
	}

	for name, content := range files {
		file, err := writer.Create(name)
		if err != nil {
			t.Fatalf("Create zip entry failed: %v", err)
		}
		if _, err := file.Write([]byte(content)); err != nil {
			t.Fatalf("Write zip entry failed: %v", err)
		}
	}

	if err := writer.Close(); err != nil {
		t.Fatalf("Close zip writer failed: %v", err)
	}

	return buffer.Bytes()
}
