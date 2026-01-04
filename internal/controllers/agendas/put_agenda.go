package agendas

import (
	"encoding/json"
	"net/http"

	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
	"middleware/example/internal/models"
	"middleware/example/internal/services/agendas"
)

func PutAgenda(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value("agendaId").(uuid.UUID)

	var agenda models.Agenda
	if err := json.NewDecoder(r.Body).Decode(&agenda); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	if err := agendas.UpdateAgenda(id, &agenda); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
