package comfyui

import "context"

func (c *Client) GetQueue(ctx context.Context) (*QueueResp, error) {
    var q QueueResp
    err := c.doJSON(ctx, "GET", "/queue", nil, &q)
    return &q, err
}

func (c *Client) ClearQueue(ctx context.Context, clearRunning bool) error {
    body := map[string]any{"clear": true, "clear_running": clearRunning}
    return c.doJSON(ctx, "POST", "/queue", body, nil)
}
