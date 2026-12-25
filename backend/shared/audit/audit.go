package audit

import (
	"backend/shared/models"
	"context"
	"encoding/json"
	"errors"
	"strings"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	MinRetentionMonths = 1
	MaxRetentionMonths = 1200

	maxIPAddressLength = 45
	maxUserAgentLength = 512

	pluginName = "audit"
)

var ErrNotRegistered = errors.New("audit.Register was not called for this database")

type Context struct {
	ActorUUID   *uuid.UUID `json:"actor_uuid,omitempty"`
	ActorEmail  string     `json:"actor_email,omitempty"`
	Service     string     `json:"service,omitempty"`
	Operation   string     `json:"operation,omitempty"`
	RequestUUID *uuid.UUID `json:"request_uuid,omitempty"`
	IPAddress   string     `json:"ip_address,omitempty"`
	UserAgent   string     `json:"user_agent,omitempty"`
}

type contextKey struct{}

func WithRequest(ctx context.Context, operation, ipAddress, userAgent string) context.Context {
	id := uuid.New()
	current := FromContext(ctx)
	current.Operation = operation
	current.RequestUUID = &id
	current.IPAddress = truncate(ipAddress, maxIPAddressLength)
	current.UserAgent = truncate(userAgent, maxUserAgentLength)
	return context.WithValue(ctx, contextKey{}, current)
}

func WithActor(ctx context.Context, user models.User) context.Context {
	current := FromContext(ctx)
	current.ActorUUID = &user.UUID
	current.ActorEmail = user.Email
	return context.WithValue(ctx, contextKey{}, current)
}

func FromContext(ctx context.Context) Context {
	current, _ := ctx.Value(contextKey{}).(Context)
	return current
}

func Record(db *gorm.DB, entry models.AuditLog) error {
	p, ok := db.Config.Plugins[pluginName].(*plugin)
	if !ok {
		return ErrNotRegistered
	}

	origin := FromContext(db.Statement.Context)
	entry.ActorUUID = origin.ActorUUID
	entry.ActorEmail = optional(origin.ActorEmail)
	entry.Service = optional(p.service)
	entry.Operation = optional(origin.Operation)
	entry.RequestUUID = origin.RequestUUID
	entry.IPAddress = optional(origin.IPAddress)
	entry.UserAgent = optional(origin.UserAgent)

	return db.Create(&entry).Error
}

type plugin struct {
	service string
}

func Register(db *gorm.DB, service string) error {
	return db.Use(&plugin{service: service})
}

func (p *plugin) Name() string { return pluginName }

func (p *plugin) Initialize(db *gorm.DB) error {
	const begin, name = "gorm:begin_transaction", "audit:context"
	return errors.Join(
		db.Callback().Create().After(begin).Before("gorm:before_create").Register(name, p.setContext),
		db.Callback().Update().After(begin).Before("gorm:before_update").Register(name, p.setContext),
		db.Callback().Delete().After(begin).Before("gorm:before_delete").Register(name, p.setContext),
	)
}

func (p *plugin) setContext(db *gorm.DB) {
	if db.Error != nil || db.DryRun {
		return
	}

	origin := FromContext(db.Statement.Context)
	origin.Service = p.service
	value, err := json.Marshal(origin)
	if err == nil {
		_, err = db.Statement.ConnPool.ExecContext(db.Statement.Context, "SELECT set_config('audit.context', $1, true)", string(value))
	}
	_ = db.AddError(err)
}

func truncate(value string, length int) string {
	value = strings.ToValidUTF8(value, "")
	if runes := []rune(value); len(runes) > length {
		value = string(runes[:length])
	}
	return value
}

func optional(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}
