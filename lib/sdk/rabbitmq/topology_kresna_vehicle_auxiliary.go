package rabbitmq

const (
	KresnaWrapperVehicleAuxiliaryQueueMasterData QueueAlias = "kresna-master-data"
)

const (
	KresnaWrapperVehicleAuxiliaryCreateRequested RoutingKeyAlias = "create-requested"
)

var KresnaWrapperVehicleAuxiliaryTopology = NewTopicTopology(
	"kresna.vehicle_auxiliary",
	map[QueueAlias]string{
		KresnaWrapperVehicleAuxiliaryQueueMasterData: "kresna.vehicle_auxiliary.master_data",
	},
	map[RoutingKeyAlias]string{
		KresnaWrapperVehicleAuxiliaryCreateRequested: JoinRoutingKey(
			"kresna",
			"vehicle_auxiliary",
			"create",
			"requested",
		),
	},
)
