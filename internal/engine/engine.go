// Package engine locates the vllm inference server this sidecar fronts and checks whether it
// is serving, using the swarm's one reachability rule for OpenAI-compatible model servers.
package engine

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"
)

// DefaultPort is vllm's standard listen port, used when nothing else is configured.
const DefaultPort = "8000"

// ServerURL returns the vllm server base URL: COFISWARM_VLLM_SERVER_URL wins, else
// http://127.0.0.1:<COFISWARM_INFER_PORT, default 8000>.
func ServerURL() string {
	if u := os.Getenv("COFISWARM_VLLM_SERVER_URL"); u != "" {
		return strings.TrimRight(u, "/")
	}
	port := os.Getenv("COFISWARM_INFER_PORT")
	if port == "" {
		port = DefaultPort
	}
	return "http://127.0.0.1:" + port
}

var client = &http.Client{Timeout: 3 * time.Second}

// Check reports nil when the server answers GET /v1/models with a 2xx within 3s, else why not.
func Check(url string) error {
	resp, err := client.Get(url + "/v1/models")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("GET %s/v1/models: %s", url, resp.Status)
	}
	return nil
}
