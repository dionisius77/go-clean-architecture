package rabbitmq

import "time"

type UserLifecycleMessage struct {
	EventID       string    `json:"event_id"`
	TenantID      string    `json:"tenant_id"`
	EntityType    string    `json:"entity_type"`
	EntityID      string    `json:"entity_id"`
	Action        string    `json:"action"`
	FieldChanged  any       `json:"field_changed"`
	OldValue      any       `json:"old_value"`
	NewValue      any       `json:"new_value"`
	ChangedBy     string    `json:"changed_by"`
	ChangedByName string    `json:"changed_by_name"`
	ChangedAt     time.Time `json:"changed_at"`
	ServiceName   string    `json:"service_name"`
	RequestID     string    `json:"request_id"`
	IPAddress     string    `json:"ip_address"`
	UserAgent     string    `json:"user_agent"`
}
