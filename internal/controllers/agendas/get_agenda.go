package agendas

import (
	"encoding/json"
	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
	"middleware/example/internal/services/agendas"
	"net/http"
)

func GetAgenda(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value("agendaId").(uuid.UUID)

	data, err := agendas.GetAgendaById(id)
	if err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	_ = json.NewEncoder(w).Encode(data)
}
