package events

import (
	"database/sql"
	"errors"

	"middleware/timetable/internal/models"
	repo "middleware/timetable/internal/repositories/events"
)

// Change représente une modification détectée sur un event
type Change struct {
	Type string
	Old  string
	New  string
}

// ProcessEvent traite un event entrant : insert, update, détection changement
func ProcessEvent(db *sql.DB, incoming *models.Event) (*Change, error) {
	existing, err := repo.GetEventByUID(db, incoming.UID)
	if err != nil {
		return nil, err
	}

	// 🆕 Nouvel event
	if existing == nil {
		err := repo.InsertEvent(db, incoming)
		if err != nil {
			return nil, err
		}
		return nil, nil // pas d'alerte lors du premier insert
	}

	// 🔁 Détection de changements
	if existing.Location != incoming.Location {
		err := repo.UpdateEvent(db, incoming)
		if err != nil {
			return nil, err
		}
		return &Change{
			Type: "LOCATION_CHANGED",
			Old:  existing.Location,
			New:  incoming.Location,
		}, nil
	}

	if existing.DTStart != incoming.DTStart || existing.DTEnd != incoming.DTEnd {
		err := repo.UpdateEvent(db, incoming)
		if err != nil {
			return nil, err
		}
		return &Change{
			Type: "TIME_CHANGED",
			Old:  existing.DTStart + " → " + existing.DTEnd,
			New:  incoming.DTStart + " → " + incoming.DTEnd,
		}, nil
	}

	if existing.LastModified != incoming.LastModified {
		err := repo.UpdateEvent(db, incoming)
		if err != nil {
			return nil, err
		}
		return &Change{
			Type: "EVENT_UPDATED",
			Old:  existing.LastModified,
			New:  incoming.LastModified,
		}, nil
	}

	// ❌ Aucun changement
	return nil, nil
}

// Sécurité (non utilisé mais utile plus tard)
var ErrInvalidEvent = errors.New("invalid event")
