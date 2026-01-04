package agendas

import (
	"errors"

	"github.com/gofrs/uuid"
	"middleware/example/internal/models"
	"middleware/example/internal/repositories/agendas"
)

// GET /agendas
func GetAgendas() ([]models.Agenda, error) {
	return agendas.GetAgendas()
}

// GET /agendas/{id}
func GetAgendaById(id uuid.UUID) (*models.Agenda, error) {
	agenda, err := agendas.GetAgendaById(id)
	if err != nil {
		return nil, err
	}
	if agenda == nil {
		return nil, errors.New("agenda not found")
	}
	return agenda, nil
}

// POST /agendas
func CreateAgenda(agenda *models.Agenda) error {
	if agenda.Name == "" || agenda.UcaId == "" {
		return errors.New("name and uca_id are required")
	}
	return agendas.CreateAgenda(agenda)
}

// PUT /agendas/{id}
func UpdateAgenda(id uuid.UUID, agenda *models.Agenda) error {
	if agenda.Name == "" || agenda.UcaId == "" {
		return errors.New("name and uca_id are required")
	}
	return agendas.UpdateAgenda(id, agenda.Name, agenda.UcaId)
}

// DELETE /agendas/{id}
func DeleteAgenda(id uuid.UUID) error {
	return agendas.DeleteAgenda(id)
}
