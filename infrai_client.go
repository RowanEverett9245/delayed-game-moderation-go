package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"time"
)

const infraiBaseURL = "https://api.infrai.cc"

type infraiEnvelope struct {
	OK       bool            `json:"ok"`
	Data     json.RawMessage `json:"data"`
	Error    json.RawMessage `json:"error"`
	Metadata json.RawMessage `json:"metadata"`
}

type InfraiClient struct {
	key    string
	client *http.Client
}

func NewInfraiClient() (*InfraiClient, error) {
	key := os.Getenv("INFRAI_API_KEY")
	if key == "" {
		return nil, fmt.Errorf("INFRAI_API_KEY is required")
	}
	return &InfraiClient{key: key, client: &http.Client{Timeout: 15 * time.Second}}, nil
}

func (c *InfraiClient) request(method, path string, payload any, result any) error {
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	for attempt := 0; attempt < 4; attempt++ {
		req, err := http.NewRequest(method, infraiBaseURL+path, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Authorization", "Bearer "+c.key)
		req.Header.Set("Content-Type", "application/json")
		requestKey := sha256.Sum256(body)
		req.Header.Set("Idempotency-Key", fmt.Sprintf("game-follow-up-%x", requestKey))
		res, err := c.client.Do(req)
		if err != nil {
			return err
		}
		responseBody, readErr := io.ReadAll(res.Body)
		res.Body.Close()
		if readErr != nil {
			return readErr
		}
		var envelope infraiEnvelope
		if err := json.Unmarshal(responseBody, &envelope); err != nil {
			return fmt.Errorf("decode Infrai response: %w", err)
		}
		if !envelope.OK {
			if res.StatusCode == http.StatusTooManyRequests && attempt < 3 {
				delay := time.Duration(1<<attempt) * 250 * time.Millisecond
				if retryAfter := res.Header.Get("Retry-After"); retryAfter != "" {
					if seconds, parseErr := strconv.Atoi(retryAfter); parseErr == nil {
						delay = time.Duration(seconds) * time.Second
					}
				}
				time.Sleep(delay)
				continue
			}
			return fmt.Errorf("Infrai request rejected (%d): %s", res.StatusCode, string(envelope.Error))
		}
		if res.StatusCode >= 500 {
			return fmt.Errorf("Infrai server response: %d", res.StatusCode)
		}
		if result != nil && len(envelope.Data) > 0 {
			return json.Unmarshal(envelope.Data, result)
		}
		return nil
	}
	return fmt.Errorf("Infrai request retry limit reached")
}

func (c *InfraiClient) createQueue(name string) error {
	return c.request(http.MethodPost, "/v1/queue/create", map[string]string{"name": name}, nil)
}

func (c *InfraiClient) deleteQueue(name string) error {
	return c.request(http.MethodDelete, "/v1/queue/delete/"+url.PathEscape(name), nil, nil)
}

func (c *InfraiClient) publish(queue string, payload any) error {
	return c.request(http.MethodPost, "/v1/queue/publish", map[string]any{"queue": queue, "payload": payload}, nil)
}

func (c *InfraiClient) createCron(taskURL string) (string, error) {
	var data struct {
		JobID string `json:"job_id"`
	}
	err := c.request(http.MethodPost, "/v1/cron/create", map[string]string{
		"cron_expr": "0 * * * *",
		"task":      taskURL,
	}, &data)
	return data.JobID, err
}

func (c *InfraiClient) deleteCron(jobID string) error {
	return c.request(http.MethodDelete, "/v1/cron/delete/"+url.PathEscape(jobID), nil, nil)
}

func (c *InfraiClient) capture(exception any) error {
	return c.request(http.MethodPost, "/v1/errors/capture", exception, nil)
}
