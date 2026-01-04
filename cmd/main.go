package main

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"

	"middleware/example/internal/controllers/agendas"
	"middleware/example/internal/controllers/alerts"
	"middleware/example/internal/helpers"
	_ "middleware/example/internal/models"
)

func main() {
	r := chi.NewRouter()

	// ===== AGENDAS (TP1 - Config API) =====
	r.Route("/agendas", func(r chi.Router) {
		r.Get("/", agendas.GetAgendas)       // GET /agendas
		r.Post("/", agendas.PostAgenda)      // POST /agendas

		r.Route("/{id}", func(r chi.Router) {
			r.Use(agendas.Context)
			r.Get("/", agendas.GetAgenda)     // GET /agendas/{id}
			r.Put("/", agendas.PutAgenda)     // PUT /agendas/{id}
			r.Delete("/", agendas.DeleteAgenda) // DELETE /agendas/{id}
		})
	})

	// ===== ALERTS (TP1 - Config API) =====
	r.Route("/alerts", func(r chi.Router) {
		r.Get("/", alerts.GetAlerts)         // GET /alerts
		r.Post("/", alerts.PostAlert)        // POST /alerts

		r.Route("/{id}", func(r chi.Router) {
			r.Use(alerts.Context)
			r.Delete("/", alerts.DeleteAlert) // DELETE /alerts/{id}
		})
	})

	logrus.Info("[INFO] Web server started. Now listening on *:8080")
	logrus.Fatalln(http.ListenAndServe(":8080", r))
}

func init() {
	db, err := helpers.OpenDB()
	if err != nil {
		logrus.Fatalf("error while opening database : %s", err.Error())
	}

	schemes := []string{
		// ===== AGENDAS =====
		`CREATE TABLE IF NOT EXISTS agendas (
			id VARCHAR(255) PRIMARY KEY NOT NULL UNIQUE,
			name VARCHAR(255) NOT NULL,
			uca_id VARCHAR(255) NOT NULL
		);`,

		// ===== ALERTS =====
		`CREATE TABLE IF NOT EXISTS alerts (
			id VARCHAR(255) PRIMARY KEY NOT NULL UNIQUE,
			agenda_id VARCHAR(255) NOT NULL,
			recipient VARCHAR(255) NOT NULL,
			type VARCHAR(50) NOT NULL
		);`,
	}

	for _, scheme := range schemes {
		if _, err := db.Exec(scheme); err != nil {
			logrus.Fatalln("Could not generate table ! Error was : " + err.Error())
		}
	}

	helpers.CloseDB(db)
}
