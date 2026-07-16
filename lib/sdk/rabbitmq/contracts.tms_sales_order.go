package rabbitmq

type TMSEventsSalesOrderCreatedAuditMessage struct {
	EventID   string                            `json:"event_id"`
	EventType string                            `json:"event_type"`
	Timestamp string                            `json:"timestamp"`
	Version   string                            `json:"version"`
	Payload   TMSEventsSalesOrderCreatedPayload `json:"payload"`
	Metadata  TMSEventsSalesOrderCreatedMeta    `json:"metadata"`
}

type TMSEventsSalesOrderCreatedPayload struct {
	EntityType    string         `json:"entity_type"`
	EntityID      string         `json:"entity_id"`
	Action        string         `json:"action"`
	OldValue      any            `json:"old_value,omitempty"`
	NewValue      any            `json:"new_value,omitempty"`
	ChangedBy     string         `json:"changed_by"`
	ChangedByName string         `json:"changed_by_name"`
	ServiceName   string         `json:"service_name"`
	Context       map[string]any `json:"context,omitempty"`
}

type TMSEventsSalesOrderCreatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsSalesOrderConfirmedAuditMessage struct {
	EventID   string                              `json:"event_id"`
	EventType string                              `json:"event_type"`
	Timestamp string                              `json:"timestamp"`
	Version   string                              `json:"version"`
	Payload   TMSEventsSalesOrderConfirmedPayload `json:"payload"`
	Metadata  TMSEventsSalesOrderConfirmedMeta    `json:"metadata"`
}

type TMSEventsSalesOrderConfirmedPayload struct {
	EntityType    string         `json:"entity_type"`
	EntityID      string         `json:"entity_id"`
	Action        string         `json:"action"`
	OldValue      any            `json:"old_value,omitempty"`
	NewValue      any            `json:"new_value,omitempty"`
	ChangedBy     string         `json:"changed_by"`
	ChangedByName string         `json:"changed_by_name"`
	ServiceName   string         `json:"service_name"`
	Context       map[string]any `json:"context,omitempty"`
}

type TMSEventsSalesOrderConfirmedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsSalesOrderUpdatedAuditMessage struct {
	EventID   string                            `json:"event_id"`
	EventType string                            `json:"event_type"`
	Timestamp string                            `json:"timestamp"`
	Version   string                            `json:"version"`
	Payload   TMSEventsSalesOrderUpdatedPayload `json:"payload"`
	Metadata  TMSEventsSalesOrderUpdatedMeta    `json:"metadata"`
}

type TMSEventsSalesOrderUpdatedPayload struct {
	EntityType    string         `json:"entity_type"`
	EntityID      string         `json:"entity_id"`
	Action        string         `json:"action"`
	OldValue      any            `json:"old_value,omitempty"`
	NewValue      any            `json:"new_value,omitempty"`
	ChangedBy     string         `json:"changed_by"`
	ChangedByName string         `json:"changed_by_name"`
	ServiceName   string         `json:"service_name"`
	Context       map[string]any `json:"context,omitempty"`
}

type TMSEventsSalesOrderUpdatedMeta struct {
	RetryCount int `json:"retry_count"`
}
