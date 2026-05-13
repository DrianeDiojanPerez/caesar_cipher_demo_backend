package handler

import (
	_ "embed"
	"net/http"

	"github.com/labstack/echo/v4"
)

//go:embed openapi.yaml
var openapiSpec []byte

const scalarHTML = `<!doctype html>
<html>
  <head>
    <title>caesar_cipher_demo_backend - API Reference</title>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
  </head>
  <body>
    <script
      id="api-reference"
      data-url="/openapi.yaml"
      data-configuration='{"theme":"alternate","defaultOpenAllTags":true,"expandAllModelSections":true,"expandAllResponses":true,"hideClientButton":false,"showSidebar":true,"showDeveloperTools":"localhost","showToolbar":"localhost","operationTitleSource":"summary","persistAuth":false,"telemetry":true,"externalUrls":{"dashboardUrl":"https://dashboard.scalar.com","registryUrl":"https://registry.scalar.com","proxyUrl":"https://proxy.scalar.com","apiBaseUrl":"https://api.scalar.com"},"layout":"modern","isEditable":false,"isLoading":false,"hideModels":false,"documentDownloadType":"both","hideTestRequestButton":false,"hideSearch":false,"showOperationId":false,"hideDarkModeToggle":false,"withDefaultFonts":true,"defaultOpenFirstTag":true,"orderSchemaPropertiesBy":"alpha","orderRequiredPropertiesFirst":true,"_integration":"html","default":false,"slug":"api-1","title":"API #1"}'
    ></script>
    <script src="https://cdn.jsdelivr.net/npm/@scalar/api-reference"></script>
  </body>
</html>`

type DocsHandler struct{}

func NewDocsHandler() *DocsHandler {
	return &DocsHandler{}
}

// Spec serves the embedded OpenAPI document.
func (h *DocsHandler) Spec(c echo.Context) error {
	return c.Blob(http.StatusOK, "application/yaml; charset=utf-8", openapiSpec)
}

// UI serves the Scalar API Reference single-page viewer.
func (h *DocsHandler) UI(c echo.Context) error {
	return c.HTML(http.StatusOK, scalarHTML)
}
