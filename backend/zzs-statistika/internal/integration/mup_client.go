package integration

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"tis-euprava/zzs-statistika/internal/domain"
)

// MUPClient pulls aggregated data from the MUP service and pushes final reports back,
// using the analyst's forwarded Bearer token for SSO-authenticated service-to-service calls.
type MUPClient struct {
	baseURL string
	client  *http.Client
}

func NewMUPClient(baseURL string) *MUPClient {
	return &MUPClient{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		client:  &http.Client{Timeout: 10 * time.Second},
	}
}

func (c *MUPClient) doJSON(ctx context.Context, method, path, bearer string, body any, out any) error {
	if c.baseURL == "" {
		return errors.New("MUP_BASE_URL nije konfigurisan")
	}

	var reader *bytes.Reader
	if body != nil {
		payload, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reader = bytes.NewReader(payload)
	} else {
		reader = bytes.NewReader(nil)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return err
	}
	if bearer != "" {
		req.Header.Set("Authorization", bearer)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("MUP poziv neuspešan: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return fmt.Errorf("MUP vratio status %d za %s", resp.StatusCode, path)
	}

	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

// FetchViolations pulls aggregated traffic-violation data from MUP (UC 6.1).
func (c *MUPClient) FetchViolations(bearer string, from, to time.Time) ([]domain.ViolationRecord, error) {
	path := fmt.Sprintf("/api/integration/violations?from=%s&to=%s", from.Format("2006-01-02"), to.Format("2006-01-02"))
	out := make([]domain.ViolationRecord, 0)
	if err := c.doJSON(context.Background(), http.MethodGet, path, bearer, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FetchCrime pulls aggregated crime data from MUP (UC 8).
func (c *MUPClient) FetchCrime(bearer string, from, to time.Time) ([]domain.CrimeRecord, error) {
	path := fmt.Sprintf("/api/integration/crime?from=%s&to=%s", from.Format("2006-01-02"), to.Format("2006-01-02"))
	out := make([]domain.CrimeRecord, 0)
	if err := c.doJSON(context.Background(), http.MethodGet, path, bearer, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// FetchResidence pulls aggregated residence data from MUP (UC 9).
func (c *MUPClient) FetchResidence(bearer string) ([]domain.ResidenceStatistic, error) {
	out := make([]domain.ResidenceStatistic, 0)
	if err := c.doJSON(context.Background(), http.MethodGet, "/api/integration/residence", bearer, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// SendReport pushes a final analytical report to MUP (UC 7).
func (c *MUPClient) SendReport(bearer string, report *domain.Report) error {
	return c.doJSON(context.Background(), http.MethodPost, "/api/integration/reports", bearer, report, nil)
}
