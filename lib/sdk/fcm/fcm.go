package fcm

import (
	"context"
	"encoding/json"

	firebase "firebase.google.com/go/v4"
	"firebase.google.com/go/v4/messaging"
	"google.golang.org/api/option"
)

type FirebaseCredentials struct {
	Type                    string `json:"type"`
	ProjectID               string `json:"project_id"`
	PrivateKeyID            string `json:"private_key_id"`
	PrivateKey              string `json:"private_key"`
	ClientEmail             string `json:"client_email"`
	ClientID                string `json:"client_id"`
	AuthURI                 string `json:"auth_uri"`
	TokenURI                string `json:"token_uri"`
	AuthProviderX509CertURL string `json:"auth_provider_x509_cert_url"`
	ClientX509CertURL       string `json:"client_x509_cert_url"`
	UniverseDomain          string `json:"universe_domain"`
}

// InitFirebaseApp initializes Firebase app from credentials file
func InitFirebaseApp(ctx context.Context, credentialsPath string) (*firebase.App, error) {
	opt := option.WithCredentialsFile(credentialsPath)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, err
	}
	return app, nil
}

func InitFirebaseAppFromCreds(ctx context.Context, creds FirebaseCredentials) (*firebase.App, error) {
	credsJSON, err := json.Marshal(creds)
	if err != nil {
		return nil, err
	}

	opt := option.WithCredentialsJSON(credsJSON)
	app, err := firebase.NewApp(ctx, nil, opt)
	if err != nil {
		return nil, err
	}
	return app, nil
}

// Adapter implementing ports.PushProvider using the real Firebase SDK
type FCMAdapter struct {
	client *messaging.Client
}

func NewFCMAdapter(app *firebase.App) (*FCMAdapter, error) {
	client, err := app.Messaging(context.Background())
	if err != nil {
		return nil, err
	}
	return &FCMAdapter{client: client}, nil
}

func (f *FCMAdapter) SendPush(ctx context.Context, token, title, body string, data map[string]string) error {
	msg := &messaging.Message{
		Notification: &messaging.Notification{
			Title: title,
			Body:  body,
		},
		Data:  data,
		Token: token,
	}

	_, err := f.client.Send(ctx, msg)
	return err
}
