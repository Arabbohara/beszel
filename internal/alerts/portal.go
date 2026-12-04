package alerts

// VegeCoop System Portal: send every system alert (CPU, memory, disk, bandwidth, temperature,
// up/down …) to the portal as structured JSON, where it opens or updates an incident ticket.
// Set PORTAL_ALERT_WEBHOOK and INCIDENT_WEBHOOK_KEY to enable. Fire-and-forget: a portal
// outage never blocks Beszel's own notifications.

import (
	"bytes"
	"encoding/json"
	"net/http"
	"os"
	"time"
)

type portalAlert struct {
	System    string  `json:"system"`
	SystemID  string  `json:"system_id"`
	Metric    string  `json:"metric"`
	Triggered bool    `json:"triggered"`
	Value     float64 `json:"value"`
	Threshold float64 `json:"threshold"`
	Unit      string  `json:"unit"`
	Minutes   uint8   `json:"minutes"`
	Title     string  `json:"title"`
	Message   string  `json:"message"`
}

var portalClient = &http.Client{Timeout: 10 * time.Second}

func notifyPortal(a portalAlert) {
	url := os.Getenv("PORTAL_ALERT_WEBHOOK")
	key := os.Getenv("INCIDENT_WEBHOOK_KEY")
	if url == "" || key == "" {
		return
	}
	body, err := json.Marshal(a)
	if err != nil {
		return
	}
	go func() {
		req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+key)
		if resp, err := portalClient.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
}
