package agendas

import (
	"encoding/json"
	"net/http"

	"middleware/example/internal/helpers"
	"middleware/example/internal/models"
	"middleware/example/internal/services/agendas"
)

func PostAgenda(w http.ResponseWriter, r *http.Request) {
	var agenda models.Agenda

	if err := json.NewDecoder(r.Body).Decode(&agenda); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	if err := agendas.CreateAgenda(&agenda); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(agenda)
}
