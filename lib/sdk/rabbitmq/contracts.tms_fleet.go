package rabbitmq

type TMSEventsFleetCreatedAuditMessage struct {
	EventID   string                       `json:"event_id"`
	EventType string                       `json:"event_type"`
	Timestamp string                       `json:"timestamp"`
	Version   string                       `json:"version"`
	Payload   TMSEventsFleetCreatedPayload `json:"payload"`
	Metadata  TMSEventsFleetCreatedMeta    `json:"metadata"`
}

type TMSEventsFleetCreatedPayload struct {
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

type TMSEventsFleetCreatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsFleetStatusUpdatedAuditMessage struct {
	EventID   string                             `json:"event_id"`
	EventType string                             `json:"event_type"`
	Timestamp string                             `json:"timestamp"`
	Version   string                             `json:"version"`
	Payload   TMSEventsFleetStatusUpdatedPayload `json:"payload"`
	Metadata  TMSEventsFleetStatusUpdatedMeta    `json:"metadata"`
}

type TMSEventsFleetStatusUpdatedPayload struct {
	EntityType    string         `json:"entity_type"`
	EntityID      string         `json:"entity_id"`
	Action        string         `json:"action"`
	OldValue      any            `json:"old_value"`
	NewValue      any            `json:"new_value"`
	ChangedBy     string         `json:"changed_by"`
	ChangedByName string         `json:"changed_by_name"`
	ServiceName   string         `json:"service_name"`
	Context       map[string]any `json:"context,omitempty"`
}

type TMSEventsFleetStatusUpdatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsFleetUpdatedAuditMessage struct {
	EventID   string                       `json:"event_id"`
	EventType string                       `json:"event_type"`
	Timestamp string                       `json:"timestamp"`
	Version   string                       `json:"version"`
	Payload   TMSEventsFleetUpdatedPayload `json:"payload"`
	Metadata  TMSEventsFleetUpdatedMeta    `json:"metadata"`
}

type TMSEventsFleetUpdatedPayload struct {
	EntityType    string `json:"entity_type"`
	EntityID      string `json:"entity_id"`
	Action        string `json:"action"`
	OldValue      any    `json:"old_value"`
	NewValue      any    `json:"new_value"`
	ChangedBy     string `json:"changed_by"`
	ChangedByName string `json:"changed_by_name"`
	ServiceName   string `json:"service_name"`
}

type TMSEventsFleetUpdatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsFleetDeletedAuditMessage struct {
	EventID   string                       `json:"event_id"`
	EventType string                       `json:"event_type"`
	Timestamp string                       `json:"timestamp"`
	Version   string                       `json:"version"`
	Payload   TMSEventsFleetDeletedPayload `json:"payload"`
	Metadata  TMSEventsFleetDeletedMeta    `json:"metadata"`
}

type TMSEventsFleetDeletedPayload struct {
	EntityType    string `json:"entity_type"`
	EntityID      string `json:"entity_id"`
	Action        string `json:"action"`
	OldValue      any    `json:"old_value"`
	NewValue      any    `json:"new_value"`
	ChangedBy     string `json:"changed_by"`
	ChangedByName string `json:"changed_by_name"`
	ServiceName   string `json:"service_name"`
}

type TMSEventsFleetDeletedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsDriverUpdatedAuditMessage struct {
	EventID   string                        `json:"event_id"`
	EventType string                        `json:"event_type"`
	Timestamp string                        `json:"timestamp"`
	Version   string                        `json:"version"`
	Payload   TMSEventsDriverUpdatedPayload `json:"payload"`
	Metadata  TMSEventsDriverUpdatedMeta    `json:"metadata"`
}

type TMSEventsDriverUpdatedPayload struct {
	EntityType    string `json:"entity_type"`
	EntityID      string `json:"entity_id"`
	Action        string `json:"action"`
	OldValue      any    `json:"old_value"`
	NewValue      any    `json:"new_value"`
	ChangedBy     string `json:"changed_by"`
	ChangedByName string `json:"changed_by_name"`
	ServiceName   string `json:"service_name"`
}

type TMSEventsDriverUpdatedMeta struct {
	RetryCount int `json:"retry_count"`
}
