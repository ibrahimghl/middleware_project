package models

import "github.com/gofrs/uuid"

type Agenda struct {
	Id    *uuid.UUID `json:"id"`
	Name  string     `json:"name"`
	UcaId string     `json:"uca_id"`
}

type Alert struct {
	Id        *uuid.UUID `json:"id"`
	AgendaId  string     `json:"agenda_id"`
	Recipient string     `json:"recipient"`
	Type      string     `json:"type"` // ALL, ROOM_CHANGE, TIME_CHANGE
}

