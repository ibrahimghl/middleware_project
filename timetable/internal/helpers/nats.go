package helpers

import "github.com/nats-io/nats.go"

var NatsConn *nats.Conn

func InitNats() error {
	var err error
	NatsConn, err = nats.Connect(nats.DefaultURL)
	return err
}

func PublishAlert(subject string, payload []byte) error {
	js, _ := NatsConn.JetStream()
	_, err := js.Publish(subject, payload)
	return err
}
