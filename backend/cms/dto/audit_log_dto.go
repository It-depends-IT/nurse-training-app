package dto

import (
	"backend/shared/models/enums"
	"time"

	"github.com/google/uuid"
)

type GetAuditLogsParams struct {
	CompanyUUID uuid.UUID         `query:"company_uuid" doc:"Only entries about data of this company"`
	ActorUUID   uuid.UUID         `query:"actor_uuid" doc:"Only what this user did"`
	RequestUUID uuid.UUID         `query:"request_uuid" doc:"Only entries of this API request"`
	Action      enums.AuditAction `query:"action" doc:"Only entries with this action"`
	Resource    string            `query:"resource" maxLength:"63" doc:"Only entries about this table, like users"`
	ResourceID  string            `query:"resource_id" doc:"Only entries about the row with this primary key. Combine it with resource."`
	From        time.Time         `query:"from" doc:"Only entries from this moment on"`
	To          time.Time         `query:"to" doc:"Only entries before this moment"`
	Before      uuid.UUID         `query:"before" doc:"Only entries older than this one. Pass the uuid of the last entry of a page to get the next page."`
	Limit       int               `query:"limit" default:"100" minimum:"1" maximum:"500" doc:"The most entries to return"`
}
