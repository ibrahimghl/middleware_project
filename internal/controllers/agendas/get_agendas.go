package agendas

import (
	"encoding/json"
	"middleware/example/internal/helpers"
	"middleware/example/internal/services/agendas"
	"net/http"
)

func GetAgendas(w http.ResponseWriter, r *http.Request) {
	data, err := agendas.GetAgendas()
	if err != nil {
		body, status := helpers.RespondError(err)
		w.WriteHeader(status)
		_, _ = w.Write(body)
		return
	}
	_ = json.NewEncoder(w).Encode(data)
}
// GetAgendas godoc
// @Summary Lister les agendas
// @Description Récupère tous les agendas configurés
// @Tags agendas
// @Produce json
// @Success 200 {array} models.Agenda
// @Router /agendas [get]
