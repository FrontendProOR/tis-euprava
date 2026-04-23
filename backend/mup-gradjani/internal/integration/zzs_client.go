package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"tis-euprava/mup-gradjani/internal/domain"
)

type ZZSClient struct {
	baseURL string
	client  *http.Client
}

func NewZZSClient(baseURL string) *ZZSClient {
	baseURL = strings.TrimRight(strings.TrimSpace(baseURL), "/")
	return &ZZSClient{
		baseURL: baseURL,
		client:  &http.Client{Timeout: 5 * time.Second},
	}
}

func (c *ZZSClient) SendEvent(event *domain.IntegrationEvent) error {
	if c.baseURL == "" {
		log.Printf("[DEBUG] ZZS_BASE_URL nije postavljen, event se ignoriše: %s", event.EventType)
		return nil // ne bacaj grešku ako ZZS nema konfigurisan
	}

	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(
		context.Background(),
		http.MethodPost,
		c.baseURL+"/api/integration/mup-events",
		bytes.NewReader(payload),
	)
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		log.Printf("[WARN] ZZS event slanje neuspešno: %v", err)
		return nil // ne bacaj grešku jer ZZS može biti privremeno nedostupan
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		log.Printf("[WARN] ZZS vratio status %d za event %s", resp.StatusCode, event.EventType)
	}

	return nil
}
