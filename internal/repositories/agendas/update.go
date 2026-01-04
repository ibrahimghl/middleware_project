package agendas

import (
	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
)

func UpdateAgenda(id uuid.UUID, name string, ucaId string) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	_, err = db.Exec(
		"UPDATE agendas SET name = ?, uca_id = ? WHERE id = ?",
		name,
		ucaId,
		id.String(),
	)

	return err
}
