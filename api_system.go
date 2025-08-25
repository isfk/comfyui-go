package comfyui

import "context"

func (c *Client) SystemStats(ctx context.Context) (*SystemStats, error) {
    var s SystemStats
    err := c.doJSON(ctx, "GET", "/system_stats", nil, &s)
    return &s, err
}
