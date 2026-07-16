package rabbitmq

type TMSEventsWorkOrderUpdatedAuditMessage struct {
	EventID   string                           `json:"event_id"`
	EventType string                           `json:"event_type"`
	Timestamp string                           `json:"timestamp"`
	Version   string                           `json:"version"`
	Payload   TMSEventsWorkOrderUpdatedPayload `json:"payload"`
}

type TMSEventsWorkOrderUpdatedPayload struct {
	EntityType    string `json:"entity_type"`
	EntityID      string `json:"entity_id"`
	Action        string `json:"action"`
	OldValue      any    `json:"old_value,omitempty"`
	NewValue      any    `json:"new_value,omitempty"`
	ChangedBy     string `json:"changed_by"`
	ChangedByName string `json:"changed_by_name"`
	ServiceName   string `json:"service_name"`
}
