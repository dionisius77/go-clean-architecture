package rabbitmq

const (
	MegaQueueMasterData QueueAlias = "master-data"
)

const (
	MegaEventVehicleTypeBatchCreated RoutingKeyAlias = "vehicle-type-batch-created"
)

var MegaVehicleTypeCommandsTopology = NewTopicTopology(
	"mega.vehicle_type.commands",
	map[QueueAlias]string{
		MegaQueueMasterData: "mega.master_data.vehicle_type",
	},
	map[RoutingKeyAlias]string{
		MegaEventVehicleTypeBatchCreated: JoinRoutingKey("mega", "vehicle_type", "batch", "created"),
	},
)
