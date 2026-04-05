package http

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	stdhttp "net/http"
	"testing"

	hertzserver "github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

func TestCreateReviewAcceptsMultipartFileWithinSizeLimit(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{})

	body, contentType := buildCreateReviewMultipartBody(t, "示例上传合同", "nda", "sample.txt", []byte("甲方：某科技公司\n乙方：某软件公司\n\n保密条款如下。"))
	resp := performRequestBytes(
		t,
		handler.Routes(hertzserver.WithMaxRequestBodySize(MaxCreateReviewRequestBodyBytes)),
		stdhttp.MethodPost,
		"/v1/reviews",
		body,
		ut.Header{Key: "Content-Type", Value: contentType},
	)

	if resp.StatusCode() != stdhttp.StatusCreated {
		t.Fatalf("expected status 201, got %d", resp.StatusCode())
	}

	var response struct {
		Message string                    `json:"message"`
		Data    domain.ContractReviewTask `json:"data"`
	}
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Data.TaskID == "" {
		t.Fatal("expected task data to be present")
	}
}

func TestCreateReviewRejectsMultipartFileOverSizeLimit(t *testing.T) {
	handler, _ := newTestHandler(t, AuthConfig{})

	body, contentType := buildCreateReviewMultipartBody(
		t,
		"超限上传合同",
		"software_development_agreement",
		"oversized.txt",
		bytes.Repeat([]byte("a"), domain.MaxReviewUploadFileBytes+1),
	)
	resp := performRequestBytes(
		t,
		handler.Routes(hertzserver.WithMaxRequestBodySize(MaxCreateReviewRequestBodyBytes)),
		stdhttp.MethodPost,
		"/v1/reviews",
		body,
		ut.Header{Key: "Content-Type", Value: contentType},
	)

	if resp.StatusCode() != stdhttp.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", resp.StatusCode())
	}

	var response responseEnvelope
	if err := json.Unmarshal(resp.Body(), &response); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if response.Message != domain.ErrReviewUploadTooLarge.Error() {
		t.Fatalf("expected oversized upload message, got %q", response.Message)
	}
}

func buildCreateReviewMultipartBody(t *testing.T, contractName, contractType, fileName string, fileData []byte) ([]byte, string) {
	t.Helper()

	var buffer bytes.Buffer
	writer := multipart.NewWriter(&buffer)

	if err := writer.WriteField("contract_name", contractName); err != nil {
		t.Fatalf("failed to write contract name: %v", err)
	}
	if err := writer.WriteField("contract_type", contractType); err != nil {
		t.Fatalf("failed to write contract type: %v", err)
	}

	fileWriter, err := writer.CreateFormFile("file", fileName)
	if err != nil {
		t.Fatalf("failed to create multipart file: %v", err)
	}
	if _, err := fileWriter.Write(fileData); err != nil {
		t.Fatalf("failed to write multipart file data: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("failed to close multipart writer: %v", err)
	}

	return buffer.Bytes(), writer.FormDataContentType()
}
