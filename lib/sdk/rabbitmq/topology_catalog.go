package rabbitmq

var Topologies = struct {
	UserTransaction               TopicTopology
	UserLifecycle                 TopicTopology
	TMSEvents                     TopicTopology
	MegaVehicleType               TopicTopology
	KresnaWrapperVehicleAuxiliary TopicTopology
	AuthRole                      TopicTopology
	AuthNotification              TopicTopology
}{
	UserTransaction:               UserTransactionTopology,
	UserLifecycle:                 UserLifecycleTopology,
	TMSEvents:                     TMSEventsTopology,
	MegaVehicleType:               MegaVehicleTypeCommandsTopology,
	KresnaWrapperVehicleAuxiliary: KresnaWrapperVehicleAuxiliaryTopology,
	AuthRole:                      AuthRoleTopology,
	AuthNotification:              AuthNotificationTopology,
}
