package consumers

import (
	"context"
	"database/sql"
	"encoding/json"
	"time"

	"github.com/nats-io/nats.go/jetstream"
	"github.com/sirupsen/logrus"

	"middleware/timetable/internal/helpers"
	"middleware/timetable/internal/models"
	"middleware/timetable/internal/services/events"
)

// EventConsumer crée (ou récupère) un consumer durable JetStream
func EventConsumer() (*jetstream.Consumer, error) {
	js, err := jetstream.New(helpers.NatsConn)
	if err != nil {
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	stream, err := js.Stream(ctx, "EVENTS")
	if err != nil {
		return nil, err
	}

	consumer, err := stream.Consumer(ctx, "TIMETABLE")
	if err != nil {
		consumer, err = stream.CreateConsumer(ctx, jetstream.ConsumerConfig{
			Durable:     "TIMETABLE",
			Name:        "TIMETABLE",
			Description: "Timetable durable consumer",
			AckPolicy:   jetstream.AckExplicitPolicy,
		})
		if err != nil {
			return nil, err
		}
		logrus.Info("Created durable consumer TIMETABLE")
	} else {
		logrus.Info("Using existing durable consumer TIMETABLE")
	}

	return &consumer, nil
}

// Consume écoute les messages EVENTS.* et traite les évènements
func Consume(consumer jetstream.Consumer) error {
	db, err := sql.Open("sqlite3", "events.db")
	if err != nil {
		return err
	}
	defer db.Close()

	cc, err := consumer.Consume(func(msg jetstream.Msg) {
		var event models.Event

		if err := json.Unmarshal(msg.Data(), &event); err != nil {
			logrus.Warnf("invalid event payload: %v", err)
			_ = msg.Ack()
			return
		}

		change, err := events.ProcessEvent(db, &event)
		if err != nil {
			logrus.Warnf("event processing error: %v", err)
			_ = msg.Ack()
			return
		}

		// 🔔 Publication d'une alerte si changement détecté
		if change != nil {
			alert := map[string]string{
				"event_uid": event.UID,
				"type":      change.Type,
				"old":       change.Old,
				"new":       change.New,
			}

			data, _ := json.Marshal(alert)
			err = helpers.PublishAlert("ALERTS.event.updated", data)
			if err != nil {
				logrus.Warnf("alert publish error: %v", err)
			} else {
				logrus.Infof("alert sent for event %s", event.UID)
			}
		}

		_ = msg.Ack()
	})

	if err != nil {
		return err
	}

	<-cc.Closed()
	cc.Stop()
	return nil
}
