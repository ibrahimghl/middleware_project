package alerts

import (
	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
	"middleware/example/internal/models"
)

func CreateAlert(alert *models.Alert) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	id, _ := uuid.NewV4()
	alert.Id = &id

	_, err = db.Exec(
		"INSERT INTO alerts (id, agenda_id, recipient, type) VALUES (?, ?, ?, ?)",
		alert.Id.String(),
		alert.AgendaId,
		alert.Recipient,
		alert.Type,
	)

	return err
}

func GetAlerts() ([]models.Alert, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	rows, err := db.Query("SELECT id, agenda_id, recipient, type FROM alerts")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	alerts := make([]models.Alert, 0)

	for rows.Next() {
		var a models.Alert
		var id string

		if err := rows.Scan(&id, &a.AgendaId, &a.Recipient, &a.Type); err != nil {
			return nil, err
		}

		uid, _ := uuid.FromString(id)
		a.Id = &uid
		alerts = append(alerts, a)
	}

	return alerts, nil
}

func DeleteAlert(id uuid.UUID) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	_, err = db.Exec("DELETE FROM alerts WHERE id = ?", id.String())
	return err
}
