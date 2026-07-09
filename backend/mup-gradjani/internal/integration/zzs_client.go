package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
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

type ZZSHealthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Timestamp string `json:"timestamp"`
}

type ZZSRequestsByTypeRow struct {
	Type  string `json:"type"`
	Count int    `json:"count"`
}

func (c *ZZSClient) GetHealth(ctx context.Context) (*ZZSHealthResponse, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("ZZS base URL is not configured")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/integration/health", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("zzs health endpoint returned status %d", resp.StatusCode)
	}

	var out ZZSHealthResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	return &out, nil
}

func (c *ZZSClient) GetRequestsByType(ctx context.Context) ([]ZZSRequestsByTypeRow, error) {
	if c.baseURL == "" {
		return nil, fmt.Errorf("ZZS base URL is not configured")
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/api/analytics/by-type", nil)
	if err != nil {
		return nil, err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("zzs requests-by-type endpoint returned status %d", resp.StatusCode)
	}

	var out []ZZSRequestsByTypeRow
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return nil, err
	}

	return out, nil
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
