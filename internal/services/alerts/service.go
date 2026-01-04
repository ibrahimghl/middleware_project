package alerts

import (
	"errors"

	"github.com/gofrs/uuid"
	"middleware/example/internal/models"
	"middleware/example/internal/repositories/alerts"
)

func GetAlerts() ([]models.Alert, error) {
	return alerts.GetAlerts()
}

func CreateAlert(alert *models.Alert) error {
	if alert.AgendaId == "" || alert.Recipient == "" {
		return errors.New("agenda_id and recipient are required")
	}

	if alert.Type == "" {
		alert.Type = "ALL"
	}

	return alerts.CreateAlert(alert)
}

func DeleteAlert(id uuid.UUID) error {
	return alerts.DeleteAlert(id)
}
