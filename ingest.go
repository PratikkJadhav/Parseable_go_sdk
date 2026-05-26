package parseable

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

func (c *Client) InsertLogs(ctx context.Context, stream string, logs []map[string]any) error {
	body, err := json.Marshal(logs)
	if err != nil {
		return err
	}

	return withRetry(3, func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost,
			c.config.URL+"/api/v1/ingest", bytes.NewBuffer(body))
		if err != nil {
			return err
		}
		req.SetBasicAuth(c.config.Username, c.config.Password)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-P-Stream", stream) // correct header

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("ingest failed: status %d", resp.StatusCode)
		}
		return nil
	})
}
