package http

import (
	"bytes"
	"testing"

	"github.com/cloudwego/hertz/pkg/app/server"
	"github.com/cloudwego/hertz/pkg/common/ut"
	"github.com/cloudwego/hertz/pkg/protocol"
)

func performRequest(t *testing.T, engine *server.Hertz, method, url, body string, headers ...ut.Header) *protocol.Response {
	t.Helper()

	var requestBody *ut.Body
	if body != "" {
		requestBody = &ut.Body{
			Body: bytes.NewBufferString(body),
			Len:  len(body),
		}
	}

	recorder := ut.PerformRequest(engine.Engine, method, url, requestBody, headers...)
	return recorder.Result()
}
