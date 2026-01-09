package events

import (
	"database/sql"

	"middleware/timetable/internal/models"
)

// GetEventByUID récupère un event par son UID
func GetEventByUID(db *sql.DB, uid string) (*models.Event, error) {
	row := db.QueryRow(`
		SELECT uid, summary, location, dtstart, dtend, last_modified
		FROM events WHERE uid = ?`, uid)

	var e models.Event
	err := row.Scan(
		&e.UID,
		&e.Summary,
		&e.Location,
		&e.DTStart,
		&e.DTEnd,
		&e.LastModified,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &e, nil
}

// InsertEvent insère un nouvel event
func InsertEvent(db *sql.DB, e *models.Event) error {
	_, err := db.Exec(`
		INSERT INTO events (uid, summary, location, dtstart, dtend, last_modified)
		VALUES (?, ?, ?, ?, ?, ?)`,
		e.UID,
		e.Summary,
		e.Location,
		e.DTStart,
		e.DTEnd,
		e.LastModified,
	)
	return err
}

// UpdateEvent met à jour un event existant
func UpdateEvent(db *sql.DB, e *models.Event) error {
	_, err := db.Exec(`
		UPDATE events
		SET summary = ?, location = ?, dtstart = ?, dtend = ?, last_modified = ?
		WHERE uid = ?`,
		e.Summary,
		e.Location,
		e.DTStart,
		e.DTEnd,
		e.LastModified,
		e.UID,
	)
	return err
}
