package agendas

import (
	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
)

func DeleteAgenda(id uuid.UUID) error {
	db, err := helpers.OpenDB()
	if err != nil {
		return err
	}
	defer helpers.CloseDB(db)

	_, err = db.Exec(
		"DELETE FROM agendas WHERE id = ?",
		id.String(),
	)

	return err
}
