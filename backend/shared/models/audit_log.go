package models

import (
	"backend/shared/models/enums"
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

type AuditLog struct {
	UUID      uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid();index:idx_audit_logs_created,priority:2;index:idx_audit_logs_company_created,priority:3" json:"uuid"`
	CreatedAt time.Time `gorm:"type:timestamptz;not null;default:clock_timestamp();autoCreateTime:false;index:idx_audit_logs_created,priority:1;index:idx_audit_logs_company_created,priority:2;index:idx_audit_logs_actor_created,priority:2;index:idx_audit_logs_resource,priority:3" json:"created_at"`

	Action enums.AuditAction `gorm:"type:audit_action;not null" json:"action"`

	ActorUUID  *uuid.UUID `gorm:"type:uuid;index:idx_audit_logs_actor_created,priority:1" json:"actor_uuid" doc:"The user who did it. Null for the system and for requests without a session, like a failed login."`
	ActorEmail *string    `gorm:"type:varchar(255)" json:"actor_email" doc:"The actor's email address at that moment"`

	CompanyUUID *uuid.UUID `gorm:"type:uuid;index:idx_audit_logs_company_created,priority:1" json:"company_uuid" doc:"The company the changed data belongs to. Null for data of no company; only general admins see those entries."`
	Resource    *string    `gorm:"type:varchar(63);index:idx_audit_logs_resource,priority:1" json:"resource" doc:"The table that was changed, like users"`
	ResourceID  *string    `gorm:"type:text;index:idx_audit_logs_resource,priority:2" json:"resource_id" doc:"Primary key of the changed row. The parts of a composite key are joined with a slash, like <user_uuid>/<role_uuid>."`

	Changes json.RawMessage `gorm:"type:jsonb" json:"changes" doc:"The changed columns, each with its old and new value: {\"name\": {\"old\": \"A\", \"new\": \"B\"}}. Values of secret columns are [REDACTED]. Events that don't change a row hold their details here."`

	Service     *string    `gorm:"type:varchar(63)" json:"service" doc:"The service that did it. Null when the database was changed directly."`
	Operation   *string    `gorm:"type:varchar(255)" json:"operation" doc:"Operation ID of the API request, like UpdateUser. Null for background jobs."`
	RequestUUID *uuid.UUID `gorm:"type:uuid;index:idx_audit_logs_request" json:"request_uuid" doc:"Shared by every entry of the same API request"`
	IPAddress   *string    `gorm:"type:varchar(45)" json:"ip_address"`
	UserAgent   *string    `gorm:"type:varchar(512)" json:"user_agent"`
}

func (AuditLog) TableName() string { return "audit_logs" }
