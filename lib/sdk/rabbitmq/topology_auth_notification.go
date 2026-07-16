package rabbitmq

const (
	AuthNotificationQueueConsumer           QueueAlias      = "auth-notification-consumer"
	AuthNotificationEventVerificationEmail  RoutingKeyAlias = "auth-notification-verification-email"
	AuthNotificationEventResendConfirmation RoutingKeyAlias = "auth-notification-resend-confirmation"
)

var AuthNotificationTopology = NewTopicTopology(
	"auth.notification",
	map[QueueAlias]string{
		AuthNotificationQueueConsumer: "notification.auth",
	},
	map[RoutingKeyAlias]string{
		AuthNotificationEventVerificationEmail:  JoinRoutingKey("auth", "notification", "verification-email"),
		AuthNotificationEventResendConfirmation: JoinRoutingKey("auth", "notification", "resend-confirmation"),
	},
)
