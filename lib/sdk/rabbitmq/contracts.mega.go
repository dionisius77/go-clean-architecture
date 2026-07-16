package rabbitmq

type MegaVehicleTypeBatchCreateMessage struct {
	Items     []MegaVehicleTypeBatchCreateItem `json:"items"`
	CreatedBy string                           `json:"created_by"`
}

type MegaVehicleTypeBatchCreateItem struct {
	CategoryID  string `json:"category_id"`
	VehicleType string `json:"vehicle_type"`
	TempTypeID  string `json:"temp_type_id"`
	IsChassis   bool   `json:"is_chassis"`
	IsContainer bool   `json:"is_container"`
	Status      string `json:"status"`
}
