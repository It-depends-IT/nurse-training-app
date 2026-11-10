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
	<script>
		window.ui = SwaggerUIBundle({
			url: {{.SpecURL}},
			dom_id: "#swagger-ui",
			deepLinking: true,
		});
	</script>
</body>
</html>
`))

// swaggerUI serves a Swagger UI page that renders the document at specURL.
func swaggerUI(title, specURL string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		_ = swaggerUIPage.Execute(c.Writer, map[string]string{
			"Title":   title,
			"Version": swaggerUIVersion,
			"SpecURL": specURL,
		})
	}
}
