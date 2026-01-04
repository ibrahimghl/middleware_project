package alerts

import (
	"encoding/json"
	"net/http"

	"middleware/example/internal/helpers"
	"middleware/example/internal/models"
	"middleware/example/internal/services/alerts"
)

func PostAlert(w http.ResponseWriter, r *http.Request) {
	var alert models.Alert

	if err := json.NewDecoder(r.Body).Decode(&alert); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	if err := alerts.CreateAlert(&alert); err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(alert)
}
