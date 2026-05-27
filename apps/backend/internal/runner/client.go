package runner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type CallbackClient struct {
	cfg  Config
	http *http.Client
}

func NewCallbackClient(cfg Config) CallbackClient {
	return CallbackClient{cfg: cfg, http: &http.Client{Timeout: 15 * time.Second}}
}

func (c CallbackClient) Progress(status, message string) {
	_ = c.post("progress", map[string]string{"status": status, "message": sanitize(message, c.cfg)})
}

func (c CallbackClient) Log(level, message string) {
	_ = c.post("logs", map[string]string{"level": level, "message": sanitize(message, c.cfg)})
}

func (c CallbackClient) Complete(artifacts []Artifact) error {
	return c.post("complete", map[string]any{"artifacts": artifacts})
}

func (c CallbackClient) Fail(message string) error {
	return c.post("fail", map[string]string{"error_message": sanitize(message, c.cfg)})
}

func (c CallbackClient) post(endpoint string, body any) error {
	payload, _ := json.Marshal(body)
	url := strings.TrimRight(c.cfg.ServerURL, "/") + "/api/runner/jobs/" + c.cfg.JobID + "/" + endpoint
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.cfg.RunnerToken)
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("callback %s failed: %s", endpoint, resp.Status)
	}
	return nil
}

func sanitize(s string, cfg Config) string {
	for _, secret := range []string{cfg.ConvexAdminKey, cfg.S3SecretKey, cfg.RunnerToken} {
		if secret != "" {
			s = strings.ReplaceAll(s, secret, "[REDACTED]")
		}
	}
	return s
}
