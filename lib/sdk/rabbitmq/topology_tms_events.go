package rabbitmq

const (
	TMSEventsQueueAuditConsumer QueueAlias = "audit-consumer"
)

const (
	TMSEventsVendorCreated       RoutingKeyAlias = "vendor-created"
	TMSEventsVendorStatusUpdated RoutingKeyAlias = "vendor-status-updated"
	TMSEventsVendorDeleted       RoutingKeyAlias = "vendor-deleted"
	TMSEventsVendorUpdated       RoutingKeyAlias = "vendor-updated"

	TMSEventsDriverCreated       RoutingKeyAlias = "driver-created"
	TMSEventsDriverStatusUpdated RoutingKeyAlias = "driver-status-updated"
	TMSEventsDriverDeleted       RoutingKeyAlias = "driver-deleted"

	TMSEventsFleetCreated       RoutingKeyAlias = "fleet-created"
	TMSEventsFleetStatusUpdated RoutingKeyAlias = "fleet-status-updated"
	TMSEventsFleetUpdated       RoutingKeyAlias = "fleet-updated"
	TMSEventsFleetDeleted       RoutingKeyAlias = "fleet-deleted"

	TMSEventsDriverUpdated RoutingKeyAlias = "driver-updated"

	TMSEventsSalesOrderCreated   RoutingKeyAlias = "salesorder-created"
	TMSEventsSalesOrderConfirmed RoutingKeyAlias = "salesorder-confirmed"
	TMSEventsSalesOrderUpdated   RoutingKeyAlias = "salesorder-updated"

	TMSEventsTransportOrderCreated RoutingKeyAlias = "transport-order-created"

	TMSEventsWorkOrderUpdated RoutingKeyAlias = "work-order-updated"
)

var TMSEventsTopology = NewTopicTopology(
	"tms.events",
	map[QueueAlias]string{
		TMSEventsQueueAuditConsumer: "audit.events",
	},
	map[RoutingKeyAlias]string{
		TMSEventsVendorCreated: JoinRoutingKey(
			"tms",
			"vendor",
			"created",
		),

		TMSEventsVendorStatusUpdated: JoinRoutingKey("tms", "vendor", "status_updated"),
		TMSEventsVendorDeleted:       JoinRoutingKey("tms", "vendor", "deleted"),
		TMSEventsVendorUpdated:       JoinRoutingKey("tms", "vendor", "updated"),

		TMSEventsDriverCreated: JoinRoutingKey(
			"tms",
			"driver",
			"created",
		),

		TMSEventsDriverStatusUpdated: JoinRoutingKey(
			"tms",
			"driver",
			"status_updated",
		),

		TMSEventsDriverDeleted: JoinRoutingKey(
			"tms",
			"driver",
			"deleted",
		),

		TMSEventsFleetCreated: JoinRoutingKey(
			"tms",
			"fleet",
			"created",
		),

		TMSEventsFleetStatusUpdated: JoinRoutingKey(
			"tms",
			"fleet",
			"status_updated",
		),

		TMSEventsFleetUpdated: JoinRoutingKey(
			"tms",
			"fleet",
			"updated",
		),

		TMSEventsFleetDeleted: JoinRoutingKey(
			"tms",
			"fleet",
			"deleted",
		),

		TMSEventsDriverUpdated: JoinRoutingKey(
			"tms",
			"driver",
			"updated",
		),

		TMSEventsSalesOrderCreated: JoinRoutingKey(
			"sos",
			"salesorder",
			"created",
		),

		TMSEventsSalesOrderConfirmed: JoinRoutingKey(
			"sos",
			"salesorder",
			"confirmed",
		),

		TMSEventsSalesOrderUpdated: JoinRoutingKey(
			"sos",
			"salesorder",
			"updated",
		),

		TMSEventsTransportOrderCreated: JoinRoutingKey(
			"tms",
			"transport-order",
			"created",
		),

		TMSEventsWorkOrderUpdated: JoinRoutingKey(
			"tms",
			"work-order",
			"updated",
		),
	},
)
