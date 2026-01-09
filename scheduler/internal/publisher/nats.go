package publisher

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nats-io/nats.go"
)

type NatsPublisher struct {
	nc *nats.Conn
	js nats.JetStreamContext
}

func NewNatsPublisher() (*NatsPublisher, error) {
	fmt.Println(">>> NATS PUBLISHER INITIALIZED <<<")

	nc, err := nats.Connect(nats.DefaultURL)
	if err != nil {
		return nil, err
	}

	js, err := nc.JetStream()
	if err != nil {
		return nil, err
	}

	_, err = js.AddStream(&nats.StreamConfig{
		Name:     "EVENTS",
		Subjects: []string{"EVENTS.>"},
	})
	if err != nil && !strings.Contains(err.Error(), "already exists") {
		return nil, err
	}

	fmt.Println(">>> STREAM EVENTS READY <<<")

	return &NatsPublisher{nc: nc, js: js}, nil
}

func (p *NatsPublisher) PublishCreate(event any) error {
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}

	_, err = p.js.Publish("EVENTS.create", data)
	return err
}

func (p *NatsPublisher) Close() {
	if p.nc != nil {
		p.nc.Close()
	}
}
