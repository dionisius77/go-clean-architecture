package rabbitmq

type TMSEventsTransportOrderCreatedAuditMessage struct {
	EventID   string                                `json:"event_id"`
	EventType string                                `json:"event_type"`
	Timestamp string                                `json:"timestamp"`
	Version   string                                `json:"version"`
	Payload   TMSEventsTransportOrderCreatedPayload `json:"payload"`
	Metadata  TMSEventsTransportOrderCreatedMeta    `json:"metadata"`
}

type TMSEventsTransportOrderCreatedPayload struct {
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

type TMSEventsTransportOrderCreatedMeta struct {
	RetryCount int `json:"retry_count"`
}
