package fcm

import "context"

type PushProvider interface {
	SendPush(ctx context.Context, token, title, body string, data map[string]string) error
}
