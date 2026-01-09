package models

type Event struct {
	UID       string `json:"uid"`
	Summary   string `json:"summary"`
	Location  string `json:"location"`
	DtStart   string `json:"dtstart"`
	DtEnd     string `json:"dtend"`
	LastModif string `json:"last_modified"`
}
