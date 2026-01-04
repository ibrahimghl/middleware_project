
package agendas

import (
	"net/http"

	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
	"middleware/example/internal/services/agendas"
)

func DeleteAgenda(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value("agendaId").(uuid.UUID)

	if err := agendas.DeleteAgenda(id); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
