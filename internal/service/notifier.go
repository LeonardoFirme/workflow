// internal/service/notifier.go
package service

import (
	"bytes"
	"encoding/json"
	"net/http"
	"time"
)

type WebhookPayload struct {
	NodeID    string    `json:"node_id"`
	OldStatus string    `json:"old_status"`
	NewStatus string    `json:"new_status"`
	Timestamp time.Time `json:"timestamp"`
}

func DispatchWebhook(url string, payload WebhookPayload) {
	go func() {
		jsonData, _ := json.Marshal(payload)
		client := &http.Client{Timeout: 5 * time.Second}
		_, _ = client.Post(url, "application/json", bytes.NewBuffer(jsonData))
	}()
}