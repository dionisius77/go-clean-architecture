package rabbitmq

const (
	AuthRoleQueueAuditLog        QueueAlias      = "auth-role-audit-log"
	AuthRoleEventBatchCreated    RoutingKeyAlias = "auth-role-batch-created"
	AuthRoleEventUpdated         RoutingKeyAlias = "auth-role-updated"
	AuthRoleEventTemplateUpdated RoutingKeyAlias = "auth-role-template-updated"
	AuthRoleEventStatusChanged   RoutingKeyAlias = "auth-role-status-changed"
	AuthRoleEventDeleted         RoutingKeyAlias = "auth-role-deleted"
)

var AuthRoleTopology = NewTopicTopology(
	"auth.role",
	map[QueueAlias]string{
		AuthRoleQueueAuditLog: "audit-log.auth.role",
	},
	map[RoutingKeyAlias]string{
		AuthRoleEventBatchCreated:    JoinRoutingKey("auth", "role", "batch", "created"),
		AuthRoleEventUpdated:         JoinRoutingKey("auth", "role", "updated"),
		AuthRoleEventTemplateUpdated: JoinRoutingKey("auth", "role", "template", "updated"),
		AuthRoleEventStatusChanged:   JoinRoutingKey("auth", "role", "status", "changed"),
		AuthRoleEventDeleted:         JoinRoutingKey("auth", "role", "deleted"),
	},
)
