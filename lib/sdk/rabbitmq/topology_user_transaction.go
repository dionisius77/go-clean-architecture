package rabbitmq

const (
	UserTransactionQueueUserConsumer    QueueAlias = "user-consumer"
	UserTransactionQueueExampleConsumer QueueAlias = "example-consumer"
)

const (
	UserTransactionEventRecorded          RoutingKeyAlias = "recorded"
	UserTransactionEventRecordedHighValue RoutingKeyAlias = "recorded-high-value"
)

var UserTransactionTopology = NewTopicTopology(
	"user.transaction",
	map[QueueAlias]string{
		UserTransactionQueueUserConsumer:    "user.transaction.user",
		UserTransactionQueueExampleConsumer: "example.user",
	},
	map[RoutingKeyAlias]string{
		UserTransactionEventRecorded:          JoinRoutingKey("user", "transaction", "recorded"),
		UserTransactionEventRecordedHighValue: JoinRoutingKey("user", "transaction", "recorded", "high-value"),
	},
)
