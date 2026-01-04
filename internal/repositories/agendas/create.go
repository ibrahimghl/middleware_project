package agendas

import (
	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
	"middleware/example/internal/models"
)

func CreateAgenda(agenda *models.Agenda) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	id, _ := uuid.NewV4()
	agenda.Id = &id

	_, err = db.Exec(
		"INSERT INTO agendas (id, name, uca_id) VALUES (?, ?, ?)",
		agenda.Id.String(),
		agenda.Name,
		agenda.UcaId,
	)

	return err
}
