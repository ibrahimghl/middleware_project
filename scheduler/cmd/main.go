package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"middleware/scheduler/internal/fetcher"
	"middleware/scheduler/internal/models"
	"middleware/scheduler/internal/publisher"
)

func main() {
	// 0️⃣ Récupération des agendas depuis Config API
	agendas, err := fetcher.GetAgendas()
	if err != nil {
		panic(err)
	}

	if len(agendas) == 0 {
		fmt.Println("Aucun agenda configuré")
		return
	}

	var ids []string
	for _, a := range agendas {
		ids = append(ids, a.UcaId)
	}

	resources := strings.Join(ids, ",")

	url := fmt.Sprintf(
		"https://edt.uca.fr/jsp/custom/modules/plannings/anonymous_cal.jsp?resources=%s&projectId=3&calType=ical&nbWeeks=2&displayConfigId=128",
		resources,
	)

	// 1️⃣ Récupération du fichier iCal
	resp, err := http.Get(url)
	if err != nil {
		panic(err)
	}
	defer resp.Body.Close()

	rawData, err := io.ReadAll(resp.Body)
	if err != nil {
		panic(err)
	}

	// 2️⃣ Parsing iCal
	scanner := bufio.NewScanner(bytes.NewReader(rawData))

	var events []models.Event
	var currentEvent models.Event
	inEvent := false

	for scanner.Scan() {
		line := scanner.Text()

		if line == "BEGIN:VEVENT" {
			inEvent = true
			currentEvent = models.Event{}
			continue
		}

		if line == "END:VEVENT" {
			inEvent = false
			events = append(events, currentEvent)
			continue
		}

		if !inEvent {
			continue
		}

		if strings.HasPrefix(line, " ") {
			continue
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			continue
		}

		key := parts[0]
		value := parts[1]

		switch key {
		case "UID":
			currentEvent.UID = value
		case "SUMMARY":
			currentEvent.Summary = value
		case "LOCATION":
			currentEvent.Location = value
		case "DTSTART":
			currentEvent.DtStart = value
		case "DTEND":
			currentEvent.DtEnd = value
		case "LAST-MODIFIED":
			currentEvent.LastModif = value
		}
	}

	// 3️⃣ Initialisation NATS (Producer)
	pub, err := publisher.NewNatsPublisher()
	if err != nil {
		panic(err)
	}
	defer pub.Close()

	// 4️⃣ Publication des events dans NATS
	for _, ev := range events {
		if err := pub.PublishCreate(ev); err != nil {
			fmt.Println("Erreur publication NATS:", err)
		}
	}

	// 5️⃣ Affichage JSON (debug)
	jsonData, _ := json.MarshalIndent(events, "", "  ")
	fmt.Println(string(jsonData))
}
