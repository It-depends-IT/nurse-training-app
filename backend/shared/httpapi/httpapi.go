package httpapi

import (
	"backend/shared/models/enums"
	"reflect"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/google/uuid"
)

func Config(title, version, description, prefix string) huma.Config {
	config := huma.DefaultConfig(title, version)
	config.Info.Description = description
	config.OpenAPIPath = prefix + "/openapi"
	config.DocsPath = ""
	config.SchemasPath = ""
	config.CreateHooks = nil

	registry := config.Components.Schemas
	registry.RegisterTypeAlias(reflect.TypeFor[uuid.UUID](), reflect.TypeFor[uuidSchema]())
	registerEnum[enums.CaseStatus](registry)
	registerEnum[enums.CaseType](registry)
	registerEnum[enums.ContentStatus](registry)
	registerEnum[enums.OptionSortType](registry)
	registerEnum[enums.QuestionType](registry)
	registerEnum[enums.UserStatus](registry)
	registerEnum[enums.RoleType](registry)
	registerEnum[enums.PermissionResource](registry)
	registerEnum[enums.PermissionAccess](registry)
	registerEnum[enums.LoginMethod](registry)
	registerEnum[enums.AuditAction](registry)
	config.OnAddOperation = append(config.OnAddOperation, markPointersNullable(registry))

	config.Components.SecuritySchemes = map[string]*huma.SecurityScheme{
		SessionSecurityScheme: {
			Type:        "apiKey",
			In:          "cookie",
			Name:        SessionCookie,
			Description: "The session cookie that /login, /login/2fa and /passkey/complete-login set. It is HttpOnly, so a browser sends it by itself.",
		},
	}

	return config
}

type uuidSchema struct{}

func (uuidSchema) Schema(huma.Registry) *huma.Schema {
	return &huma.Schema{Type: huma.TypeString, Format: "uuid"}
}

type enum interface {
	~string
	EnumValues() []string
}

type enumSchema[E enum] struct{}

func (enumSchema[E]) Schema(huma.Registry) *huma.Schema {
	var zero E
	schema := &huma.Schema{Type: huma.TypeString}
	for _, v := range zero.EnumValues() {
		schema.Enum = append(schema.Enum, v)
	}
	return schema
}

func registerEnum[E enum](registry huma.Registry) {
	registry.RegisterTypeAlias(reflect.TypeFor[E](), reflect.TypeFor[enumSchema[E]]())
}

func markPointersNullable(registry huma.Registry) huma.AddOpFunc {
	const prefix = "#/components/schemas/"

	return func(*huma.OpenAPI, *huma.Operation) {
		for name, schema := range registry.Map() {
			t := registry.TypeFromRef(prefix + name)
			if t == nil || t.Kind() != reflect.Struct {
				continue
			}
			for _, field := range reflect.VisibleFields(t) {
				if field.Anonymous || !field.IsExported() || field.Type.Kind() != reflect.Pointer {
					continue
				}
				if _, explicit := field.Tag.Lookup("nullable"); explicit {
					continue
				}
				jsonName, opts, _ := strings.Cut(field.Tag.Get("json"), ",")
				if jsonName == "-" || strings.Contains(opts, "omitempty") {
					continue
				}
				if jsonName == "" {
					jsonName = field.Name
				}
				if prop := schema.Properties[jsonName]; prop != nil && prop.Ref == "" {
					prop.Nullable = true
				}
			}
		}
	}
}
