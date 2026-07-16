package rabbitmq

const (
	UserLifecycleQueueAuditLog QueueAlias = "audit-log"
)

const (
	UserLifecycleEventCreated RoutingKeyAlias = "created"
	UserLifecycleEventUpdated RoutingKeyAlias = "updated"
)

var UserLifecycleTopology = NewTopicTopology(
	"user.lifecycle",
	map[QueueAlias]string{
		UserLifecycleQueueAuditLog: "audit-log.user.lifecycle",
	},
	map[RoutingKeyAlias]string{
		UserLifecycleEventCreated: JoinRoutingKey("user", "created"),
		UserLifecycleEventUpdated: JoinRoutingKey("user", "updated"),
	},
)
