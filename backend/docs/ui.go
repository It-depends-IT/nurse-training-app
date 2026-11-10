package main

import (
	"html/template"

	"github.com/gin-gonic/gin"
)

const swaggerUIVersion = "5.33.3"

var swaggerUIPage = template.Must(template.New("swagger-ui").Parse(`<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>{{.Title}}</title>
	<link rel="stylesheet" href="https://cdn.jsdelivr.net/npm/swagger-ui-dist@{{.Version}}/swagger-ui.css">
</head>
<body>
	<div id="swagger-ui"></div>
	<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@{{.Version}}/swagger-ui-bundle.js"></script>
	<script src="https://cdn.jsdelivr.net/npm/swagger-ui-dist@{{.Version}}/swagger-ui-standalone-preset.js"></script>
	<script>
		window.ui = SwaggerUIBundle({
			urls: {{.Definitions}},
			"urls.primaryName": {{.Primary}},
			dom_id: "#swagger-ui",
			deepLinking: true,
			presets: [SwaggerUIBundle.presets.apis, SwaggerUIStandalonePreset],
			plugins: [SwaggerUIBundle.plugins.DownloadUrl],
			layout: "StandaloneLayout",
		});
	</script>
</body>
</html>
`))

type definition struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func swaggerUI(title string, definitions []definition) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		_ = swaggerUIPage.Execute(c.Writer, map[string]any{
			"Title":       title,
			"Version":     swaggerUIVersion,
			"Definitions": definitions,
			"Primary":     definitions[0].Name,
		})
	}
}
