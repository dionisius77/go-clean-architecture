package rabbitmq

import "time"

type AuthRoleBatchCreatedMessage struct {
	EventID       string    `json:"event_id"`
	CreatedIDs    []string  `json:"created_ids"`
	Total         int       `json:"total"`
	TenantID      string    `json:"tenant_id"`
	CreatedBy     string    `json:"created_by"`
	CreatedByName string    `json:"created_by_name"`
	ServiceName   string    `json:"service_name"`
	CreatedAt     time.Time `json:"created_at"`
}

type AuthRoleUpdatedMessage struct {
	EventID       string         `json:"event_id"`
	RoleID        string         `json:"role_id"`
	ApplyScope    string         `json:"apply_scope"`
	OldPermission map[string]any `json:"old_permission"`
	NewPermission map[string]any `json:"new_permission"`
	TenantID      string         `json:"tenant_id"`
	UpdatedBy     string         `json:"updated_by"`
	UpdatedByName string         `json:"updated_by_name"`
	ServiceName   string         `json:"service_name"`
	UpdatedAt     time.Time      `json:"updated_at"`
}

type AuthRoleStatusChangedMessage struct {
	EventID       string    `json:"event_id"`
	IDs           []string  `json:"ids"`
	NewStatus     string    `json:"new_status"`
	UpdatedCount  int       `json:"updated_count"`
	TenantID      string    `json:"tenant_id"`
	ChangedBy     string    `json:"changed_by"`
	ChangedByName string    `json:"changed_by_name"`
	ServiceName   string    `json:"service_name"`
	ChangedAt     time.Time `json:"changed_at"`
}

type AuthRoleDeletedMessage struct {
	EventID       string    `json:"event_id"`
	RoleID        string    `json:"role_id"`
	TenantID      string    `json:"tenant_id"`
	DeletedBy     string    `json:"deleted_by"`
	DeletedByName string    `json:"deleted_by_name"`
	ServiceName   string    `json:"service_name"`
	DeletedAt     time.Time `json:"deleted_at"`
}
