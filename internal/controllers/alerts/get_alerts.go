package alerts

import (
	"encoding/json"
	"net/http"

	"middleware/example/internal/helpers"
	"middleware/example/internal/services/alerts"
)

func GetAlerts(w http.ResponseWriter, r *http.Request) {
	data, err := alerts.GetAlerts()
	if err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}

	_ = json.NewEncoder(w).Encode(data)
}
