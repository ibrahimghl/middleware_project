package agendas

import (
	"database/sql"

	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
	"middleware/example/internal/models"
)

func GetAgendas() ([]models.Agenda, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	rows, err := db.Query("SELECT id, name, uca_id FROM agendas")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	// ✅ IMPORTANT : slice initialisé
	agendas := make([]models.Agenda, 0)

	for rows.Next() {
		var a models.Agenda
		var id string

		if err := rows.Scan(&id, &a.Name, &a.UcaId); err != nil {
			return nil, err
		}

		uid, _ := uuid.FromString(id)
		a.Id = &uid
		agendas = append(agendas, a)
	}

	return agendas, nil
}

func GetAgendaById(id uuid.UUID) (*models.Agenda, error) {
	db, err := helpers.OpenDB()
	if err != nil {
		return nil, err
	}
	defer helpers.CloseDB(db)

	row := db.QueryRow(
		"SELECT id, name, uca_id FROM agendas WHERE id = ?",
		id.String(),
	)

	var a models.Agenda
	var uid string

	if err := row.Scan(&uid, &a.Name, &a.UcaId); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	parsed, _ := uuid.FromString(uid)
	a.Id = &parsed
	return &a, nil
}
