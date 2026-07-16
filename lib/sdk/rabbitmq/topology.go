package rabbitmq

import "strings"

type Exchange struct {
	name string
}

type Queue struct {
	name string
}

func NewExchange(name string) Exchange {
	return Exchange{name: name}
}

func NewQueue(name string) Queue {
	return Queue{name: name}
}

func (e Exchange) Name() string {
	return e.name
}

func (q Queue) Name() string {
	return q.name
}

type TopicTopology struct {
	Exchange    Exchange
	queues      map[QueueAlias]Queue
	routingKeys map[RoutingKeyAlias]string
}

type (
	QueueAlias      string
	RoutingKeyAlias string
)

func NewTopicTopology(exchange string, queues map[QueueAlias]string, routingKeys map[RoutingKeyAlias]string) TopicTopology {
	t := TopicTopology{
		Exchange:    NewExchange(exchange),
		queues:      map[QueueAlias]Queue{},
		routingKeys: map[RoutingKeyAlias]string{},
	}

	for key, name := range queues {
		t.queues[key] = NewQueue(name)
	}

	for key, routingKey := range routingKeys {
		t.routingKeys[key] = routingKey
	}

	return t
}

func (t TopicTopology) Queue(alias QueueAlias) Queue {
	queue, ok := t.queues[alias]
	if !ok {
		panic("rabbitmq topology queue alias not found: " + string(alias))
	}

	return queue
}

func (t TopicTopology) RoutingKey(alias RoutingKeyAlias) string {
	routingKey, ok := t.routingKeys[alias]
	if !ok {
		panic("rabbitmq topology routing key alias not found: " + string(alias))
	}

	return routingKey
}

func JoinRoutingKey(parts ...string) string {
	return strings.Join(parts, ".")
}
