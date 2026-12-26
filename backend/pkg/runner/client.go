package runner

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

type Health struct {
	URL       string `json:"url"`
	Reachable bool   `json:"reachable"`
	Status    string `json:"status"`
	Role      string `json:"role,omitempty"`
	Error     string `json:"error,omitempty"`
}

type CudaSide struct {
	Available bool   `json:"available"`
	Name      string `json:"name,omitempty"`
	Driver    string `json:"driver,omitempty"`
	Cuda      string `json:"cuda,omitempty"`
	Version   string `json:"version,omitempty"`
	Build     string `json:"build,omitempty"`
	MemoryMiB int    `json:"memory_mib,omitempty"`
	Reason    string `json:"reason,omitempty"`
}

type CudaProbe struct {
	Available bool      `json:"available"`
	Reason    string    `json:"reason,omitempty"`
	Host      *CudaSide `json:"host,omitempty"`
	Torch     *CudaSide `json:"torch,omitempty"`
}

type Capabilities struct {
	Role      string    `json:"role"`
	Reachable bool      `json:"reachable"`
	Cuda      CudaProbe `json:"cuda"`
	Venvs     []string  `json:"venvs,omitempty"`
	Error     string    `json:"error,omitempty"`
}

type Client struct {
	bandURL  string
	pianoURL string
	http     *http.Client
}

func NewClient(bandURL, pianoURL string) *Client {
	return &Client{
		bandURL:  strings.TrimRight(bandURL, "/"),
		pianoURL: strings.TrimRight(pianoURL, "/"),
		http:     &http.Client{Timeout: 3 * time.Second},
	}
}

func (c *Client) BandHealth(ctx context.Context) Health {
	return c.fetchHealth(ctx, c.bandURL, "band")
}

func (c *Client) PianoHealth(ctx context.Context) Health {
	return c.fetchHealth(ctx, c.pianoURL, "piano")
}

func (c *Client) BandCapabilities(ctx context.Context) Capabilities {
	return c.fetchCaps(ctx, c.bandURL, "band")
}

func (c *Client) PianoCapabilities(ctx context.Context) Capabilities {
	return c.fetchCaps(ctx, c.pianoURL, "piano")
}

func (c *Client) fetchHealth(ctx context.Context, base, role string) Health {
	out := Health{URL: base, Role: role, Status: "unreachable"}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/internal/health", nil)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	resp, err := c.http.Do(req)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		out.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return out
	}
	var payload struct {
		Status string `json:"status"`
		Role   string `json:"role"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&payload)
	out.Reachable = true
	if payload.Status != "" {
		out.Status = payload.Status
	} else {
		out.Status = "ok"
	}
	if payload.Role != "" {
		out.Role = payload.Role
	}
	return out
}

func (c *Client) fetchCaps(ctx context.Context, base, role string) Capabilities {
	out := Capabilities{
		Role: role,
		Cuda: CudaProbe{Available: false, Reason: "运行时未连接"},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"/internal/capabilities", nil)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	resp, err := c.http.Do(req)
	if err != nil {
		out.Error = err.Error()
		return out
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		out.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return out
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		out.Error = err.Error()
		return out
	}
	out.Reachable = true
	if out.Role == "" {
		out.Role = role
	}
	return out
}
