package rabbitmq

type CreateVehicleAuxiliaryRequestedItem struct {
	CategoryID    string `json:"category_id"`
	AuxiliaryName string `json:"auxiliary_name"`
	Status        string `json:"status"`
	CreatedBy     string `json:"created_by"`
}

type CreateVehicleAuxiliaryRequestedMessage struct {
	Items []CreateVehicleAuxiliaryRequestedItem `json:"items"`
}
