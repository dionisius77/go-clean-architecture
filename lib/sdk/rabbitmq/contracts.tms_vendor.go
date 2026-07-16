package rabbitmq

type TMSEventsVendorCreatedAuditMessage struct {
	EventID   string                        `json:"event_id"`
	EventType string                        `json:"event_type"`
	Timestamp string                        `json:"timestamp"`
	Version   string                        `json:"version"`
	Payload   TMSEventsVendorCreatedPayload `json:"payload"`
	Metadata  TMSEventsVendorCreatedMeta    `json:"metadata"`
}

type TMSEventsVendorCreatedPayload struct {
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

type TMSEventsVendorCreatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsVendorStatusUpdatedAuditMessage struct {
	EventID   string                              `json:"event_id"`
	EventType string                              `json:"event_type"`
	Timestamp string                              `json:"timestamp"`
	Version   string                              `json:"version"`
	Payload   TMSEventsVendorStatusUpdatedPayload `json:"payload"`
	Metadata  TMSEventsVendorStatusUpdatedMeta    `json:"metadata"`
}

type TMSEventsVendorStatusUpdatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsVendorStatusUpdatedPayload struct {
	EntityType    string         `json:"entity_type"`
	EntityID      string         `json:"entity_id"`
	Action        string         `json:"action"`
	OldValue      map[string]any `json:"old_value"`
	NewValue      map[string]any `json:"new_value"`
	ChangedBy     string         `json:"changed_by"`
	ChangedByName string         `json:"changed_by_name"`
	ServiceName   string         `json:"service_name"`
	Context       map[string]any `json:"context"`
}

type TMSEventsVendorDeletedAuditMessage struct {
	EventID   string                        `json:"event_id"`
	EventType string                        `json:"event_type"`
	Timestamp string                        `json:"timestamp"`
	Version   string                        `json:"version"`
	Payload   TMSEventsVendorDeletedPayload `json:"payload"`
	Metadata  TMSEventsVendorDeletedMeta    `json:"metadata"`
}

type TMSEventsVendorDeletedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsVendorDeletedPayload struct {
	EntityType    string         `json:"entity_type"`
	EntityID      string         `json:"entity_id"`
	Action        string         `json:"action"`
	OldValue      any            `json:"old_value"`
	NewValue      any            `json:"new_value"`
	ChangedBy     string         `json:"changed_by"`
	ChangedByName string         `json:"changed_by_name"`
	ServiceName   string         `json:"service_name"`
	Context       map[string]any `json:"context"`
}

type TMSEventsDriverCreatedAuditMessage struct {
	EventID   string                        `json:"event_id"`
	EventType string                        `json:"event_type"`
	Timestamp string                        `json:"timestamp"`
	Version   string                        `json:"version"`
	Payload   TMSEventsDriverCreatedPayload `json:"payload"`
	Metadata  TMSEventsDriverCreatedMeta    `json:"metadata"`
}

type TMSEventsDriverCreatedPayload struct {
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

type TMSEventsDriverCreatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsDriverStatusUpdatedAuditMessage struct {
	EventID   string                              `json:"event_id"`
	EventType string                              `json:"event_type"`
	Timestamp string                              `json:"timestamp"`
	Version   string                              `json:"version"`
	Payload   TMSEventsDriverStatusUpdatedPayload `json:"payload"`
	Metadata  TMSEventsDriverStatusUpdatedMeta    `json:"metadata"`
}

type TMSEventsDriverStatusUpdatedPayload struct {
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

type TMSEventsDriverStatusUpdatedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsDriverDeletedAuditMessage struct {
	EventID   string                        `json:"event_id"`
	EventType string                        `json:"event_type"`
	Timestamp string                        `json:"timestamp"`
	Version   string                        `json:"version"`
	Payload   TMSEventsDriverDeletedPayload `json:"payload"`
	Metadata  TMSEventsDriverDeletedMeta    `json:"metadata"`
}

type TMSEventsDriverDeletedPayload struct {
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

type TMSEventsDriverDeletedMeta struct {
	RetryCount int `json:"retry_count"`
}

type TMSEventsVendorUpdatedAuditMessage struct {
	EventID   string                        `json:"event_id"`
	EventType string                        `json:"event_type"`
	Timestamp string                        `json:"timestamp"`
	Version   string                        `json:"version"`
	Payload   TMSEventsVendorUpdatedPayload `json:"payload"`
	Metadata  TMSEventsVendorUpdatedMeta    `json:"metadata"`
}

type TMSEventsVendorUpdatedPayload struct {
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

type TMSEventsVendorUpdatedMeta struct {
	RetryCount int `json:"retry_count"`
}
