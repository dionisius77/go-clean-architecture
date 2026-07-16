package rabbitmq

type UserTransactionRecordedMessage struct {
	Email  string `json:"email"`
	Name   string `json:"name"`
	Amount int64  `json:"amount"`
}

type UserTransactionRecordedHighValueMessage struct {
	Email       string `json:"email"`
	Name        string `json:"name"`
	Amount      int64  `json:"amount"`
	AlertReason string `json:"alert_reason"`
}
