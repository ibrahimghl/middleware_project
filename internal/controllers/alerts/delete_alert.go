package alerts

import (
	"net/http"

	"github.com/gofrs/uuid"
	"middleware/example/internal/helpers"
	"middleware/example/internal/services/alerts"
)

func DeleteAlert(w http.ResponseWriter, r *http.Request) {
	id := r.Context().Value("alertId").(uuid.UUID)

	if err := alerts.DeleteAlert(id); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
