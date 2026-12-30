package githubapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/dennislee928/github-recap-2025/internal/config"
)

type Client struct {
	cfg  config.Config
	http *http.Client
}

func New(cfg config.Config) *Client {
	return &Client{
		cfg:  cfg,
		http: &http.Client{Timeout: 45 * time.Second},
	}
}

func (c *Client) doGraphQL(ctx context.Context, query string, variables map[string]any, out any) error {
	payload := map[string]any{
		"query":     query,
		"variables": variables,
	}
	b, _ := json.Marshal(payload)

	var body []byte
	for attempt := 1; ; attempt++ {
		req, err := http.NewRequestWithContext(ctx, "POST", c.cfg.GraphQLEnd, bytes.NewReader(b))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "bearer "+c.cfg.Token)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Accept", "application/json")

		resp, err := c.http.Do(req)
		status := 0
		if err == nil {
			status = resp.StatusCode
			body, err = io.ReadAll(resp.Body)
			resp.Body.Close()
		}
		if err == nil && status < 300 {
			break
		}
		if attempt < 4 && (err != nil || status >= 500) {
			time.Sleep(time.Duration(attempt*attempt) * 2 * time.Second)
			continue
		}
		if err != nil {
			return err
		}
		return &httpError{status: status, body: body}
	}

	var envelope struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		return fmt.Errorf("graphql decode envelope: %w", err)
	}
	if len(envelope.Errors) > 0 {
		return fmt.Errorf("graphql errors: %v", envelope.Errors[0].Message)
	}
	if err := json.Unmarshal(envelope.Data, out); err != nil {
		return fmt.Errorf("graphql decode data: %w", err)
	}
	return nil
}

type httpError struct {
	status int
	body   []byte
}

func (e *httpError) Error() string { return fmt.Sprintf("graphql http %d: %.200s", e.status, e.body) }

func isServerError(err error) bool {
	var e *httpError
	return errors.As(err, &e) && e.status >= 500
}
