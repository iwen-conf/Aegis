package http

import (
	"embed"
	"net/http"
)

//go:embed openapi.yaml
var openAPIFS embed.FS

func openAPIHandler() http.Handler {
	return http.FileServer(http.FS(openAPIFS))
}
