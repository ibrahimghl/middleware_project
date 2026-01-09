package fetcher

import (
	"encoding/json"
	"fmt"
	"net/http"

	"middleware/scheduler/internal/models"
)

func GetAgendas() ([]models.Agenda, error) {
	resp, err := http.Get("http://localhost:8080/agendas")
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("config api returned %d", resp.StatusCode)
	}

	var agendas []models.Agenda
	if err := json.NewDecoder(resp.Body).Decode(&agendas); err != nil {
		return nil, err
	}

	return agendas, nil
}
