package comfyui

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"sync"

	"github.com/gorilla/websocket"
)

type Client struct {
	baseURL  string
	http     *http.Client
	wsDialer *websocket.Dialer

	wsConn *websocket.Conn
	wsOnce sync.Once
	wsErr  error
}

type Option func(*Client)

// WithPort 通过端口号覆盖默认 8188
func WithPort(port string) Option {
	return func(c *Client) {
		c.baseURL = fmt.Sprintf("http://localhost:%s", port)
	}
}

// NewClient 支持可变参数 Option
func NewClient(opts ...Option) *Client {
	// 默认端口
	port := "8188"
	if v := os.Getenv("COMFYUI_PORT"); v != "" {
		port = v
	}

	c := &Client{
		baseURL:  fmt.Sprintf("http://localhost:%s", port),
		http:     &http.Client{},
		wsDialer: websocket.DefaultDialer,
	}

	// 应用选项
	for _, opt := range opts {
		opt(c)
	}
	return c
}

func (c *Client) doJSON(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, _ := json.Marshal(in)
		body = bytes.NewReader(b)
	}
	req, _ := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("comfyui: %s %s -> %d %s", method, path, resp.StatusCode, string(b))
	}
	if out != nil {
		return json.NewDecoder(resp.Body).Decode(out)
	}
	return nil
}

func (c *Client) WS(ctx context.Context, clientId string) (*websocket.Conn, error) {
	c.wsOnce.Do(func() {
		q := url.Values{}
		if clientId == "" {
			clientId = "comfyui-go"
		}
		q.Set("clientId", clientId)
		wsURL := "ws://" + c.baseURL[len("http://"):] + "/ws?" + q.Encode()
		c.wsConn, _, c.wsErr = c.wsDialer.DialContext(ctx, wsURL, nil)
	})
	return c.wsConn, c.wsErr
}
