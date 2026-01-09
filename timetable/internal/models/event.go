package models

// Event représente un cours issu de l'emploi du temps (iCal)
type Event struct {
	UID          string `json:"uid"`
	Summary      string `json:"summary"`
	Location     string `json:"location"`
	DTStart      string `json:"dtstart"`
	DTEnd        string `json:"dtend"`
	LastModified string `json:"last_modified"`
}
