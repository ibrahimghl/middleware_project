package main

import (
	"context"
	"database/sql"
	"log"
	"net/http"
	"os"
	"os/signal"

	_ "github.com/mattn/go-sqlite3"
	"github.com/sirupsen/logrus"

	"middleware/timetable/internal/consumers"
	"middleware/timetable/internal/helpers"
)

func main() {
	// 🔌 Connexion NATS
	err := helpers.InitNats()
	if err != nil {
		logrus.Fatalf("NATS connection error: %v", err)
	}
	log.Println("NATS connected")

	// 🧵 Lancer le consumer NATS dans une goroutine
	go func() {
		consumer, err := consumers.EventConsumer()
		if err != nil {
			logrus.Warnf("error during nats consumer creation : %v", err)
			return
		}

		err = consumers.Consume(*consumer)
		if err != nil {
			logrus.Warnf("error during nats consume : %v", err)
		}
	}()

	// 🌐 (Placeholder) Serveur HTTP
	go func() {
		log.Println("HTTP server started (placeholder)")
		log.Fatal(http.ListenAndServe(":8081", nil))
	}()

	// ⛔ Maintenir le programme en vie
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit

	log.Println("Timetable service stopped")
}

func init() {
	// 🗄️ Initialisation SQLite
	db, err := sql.Open("sqlite3", "events.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	schema := `
	CREATE TABLE IF NOT EXISTS events (
		uid TEXT PRIMARY KEY,
		summary TEXT,
		location TEXT,
		dtstart TEXT,
		dtend TEXT,
		last_modified TEXT
	);`

	if _, err := db.Exec(schema); err != nil {
		panic(err)
	}

	// 👌 Vérification NATS au démarrage (optionnel mais propre)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	_ = ctx
}
