package parseable

import (
	"context"
	"fmt"
	"io"
	"net/http"
)

const (
	apiVersion = "/v1"
	streamPath = "/api" + apiVersion + "/logstream/"
)

func (c *Client) CreateStream(ctx context.Context, name string) error {
	url := fmt.Sprintf("%s%s%s", c.config.URL, streamPath, name)

	return withRetry(3, func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, nil)
		if err != nil {
			return err
		}
		req.SetBasicAuth(c.config.Username, c.config.Password)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("failed: status %d, body: %s", resp.StatusCode, body)
		}

		return err
	})
}

func (c *Client) DeleteStream(ctx context.Context, name string) error {
	url := fmt.Sprintf("%s%s%s", c.config.URL, streamPath, name)

	return withRetry(3, func() error {
		req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
		if err != nil {
			return err
		}
		req.SetBasicAuth(c.config.Username, c.config.Password)

		resp, err := c.httpClient.Do(req)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return fmt.Errorf("failed: status %d, body: %s", resp.StatusCode, body)
		}

		return err
	})

}
