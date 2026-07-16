package rabbitmq

type AuthNotificationVerificationEmailMessage struct {
	To      string `json:"to"`
	Token   string `json:"token"`
	BaseURL string `json:"base_url"`
	Type    string `json:"type"` // "verification" | "resend"
}
