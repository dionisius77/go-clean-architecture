package rabbitmq

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestNormalizeTopologyName(t *testing.T) {
	got := normalizeTopologyName("user_created_event")
	if got != "user-created-event" {
		t.Fatalf("expected normalized name to replace underscores, got %q", got)
	}
}

func TestJoinRoutingKey(t *testing.T) {
	got := JoinRoutingKey("user", "transaction", "recorded")
	if got != "user.transaction.recorded" {
		t.Fatalf("expected joined routing key, got %q", got)
	}
}

func TestExchangeNameUsesEnvPrefix(t *testing.T) {
	client := &RabbitMQClient{
		Cfg: &Config{Env: "dev"},
	}

	got := client.exchangeName(Topologies.UserTransaction.Exchange)
	if got != "dev-user-transaction" {
		t.Fatalf("expected env-prefixed exchange name, got %q", got)
	}
}

func TestQueueNameUsesEnvPrefixAndNormalization(t *testing.T) {
	client := &RabbitMQClient{
		Cfg: &Config{Env: "local_env"},
	}

	got := client.queueName(NewQueue("user_events"))
	if got != "local-env-user-events" {
		t.Fatalf("expected normalized queue name, got %q", got)
	}
}

func TestExchangeNameKeepsDotForTopicNaming(t *testing.T) {
	client := &RabbitMQClient{
		Cfg: &Config{Env: "staging"},
	}

	got := client.exchangeName(Topologies.TMSEvents.Exchange)
	if got != "staging-tms.events" {
		t.Fatalf("expected env-prefixed exchange name with dot preserved, got %q", got)
	}
}

func TestUserTransactionTopicContracts(t *testing.T) {
	if Topologies.UserTransaction.Queue(UserTransactionQueueUserConsumer).Name() != "user-transaction-user" {
		t.Fatalf("unexpected user transaction queue name: %q", Topologies.UserTransaction.Queue(UserTransactionQueueUserConsumer).Name())
	}

	if Topologies.UserTransaction.RoutingKey(UserTransactionEventRecorded) != "user.transaction.recorded" {
		t.Fatalf("unexpected user transaction routing key: %q", Topologies.UserTransaction.RoutingKey(UserTransactionEventRecorded))
	}

	if Topologies.UserTransaction.RoutingKey(UserTransactionEventRecordedHighValue) != "user.transaction.recorded.high-value" {
		t.Fatalf("unexpected high-value user transaction routing key: %q", Topologies.UserTransaction.RoutingKey(UserTransactionEventRecordedHighValue))
	}
}

func TestTopologyCatalogContracts(t *testing.T) {
	if Topologies.UserTransaction.Exchange.Name() != "user-transaction" {
		t.Fatalf("unexpected user transaction exchange name: %q", Topologies.UserTransaction.Exchange.Name())
	}

	if Topologies.TMSEvents.Queue(TMSEventsQueueAuditConsumer).Name() != "audit-events" {
		t.Fatalf("unexpected audit queue name: %q", Topologies.TMSEvents.Queue(TMSEventsQueueAuditConsumer).Name())
	}
}

func TestApplyDefaults(t *testing.T) {
	cfg := &Config{}
	applyDefaults(cfg)

	if cfg.PublishMaxRetries != 3 {
		t.Fatalf("expected PublishMaxRetries=3, got %d", cfg.PublishMaxRetries)
	}
	if cfg.PublishBackoffBase != 100*time.Millisecond {
		t.Fatalf("expected PublishBackoffBase=100ms, got %s", cfg.PublishBackoffBase)
	}
	if cfg.ReconnectInterval != 2*time.Second {
		t.Fatalf("expected ReconnectInterval=2s, got %s", cfg.ReconnectInterval)
	}
}

func TestPublishBackoff(t *testing.T) {
	c := &RabbitMQClient{
		Cfg: &Config{PublishBackoffBase: 100 * time.Millisecond},
	}

	if got := c.publishBackoff(0); got != 100*time.Millisecond {
		t.Fatalf("attempt0 backoff mismatch: %s", got)
	}
	if got := c.publishBackoff(1); got != 300*time.Millisecond {
		t.Fatalf("attempt1 backoff mismatch: %s", got)
	}
	if got := c.publishBackoff(2); got != 900*time.Millisecond {
		t.Fatalf("attempt2 backoff mismatch: %s", got)
	}
}

func TestIsTransientPublishError(t *testing.T) {
	if !isTransientPublishError(errors.New("Exception (504) Reason: \"channel/connection is not open\"")) {
		t.Fatal("expected transient for channel/connection is not open")
	}
	if !isTransientPublishError(errors.New("EOF")) {
		t.Fatal("expected transient for EOF")
	}
	if isTransientPublishError(context.Canceled) {
		t.Fatal("context canceled should not be transient")
	}
	if isTransientPublishError(errors.New("invalid routing key format")) {
		t.Fatal("non-transient error should not be transient")
	}
}
