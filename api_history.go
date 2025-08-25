package comfyui

import "context"

func (c *Client) GetHistory(ctx context.Context, promptID string) (*HistoryItem, error) {
    var h HistoryItem
    err := c.doJSON(ctx, "GET", "/history/"+promptID, nil, &h)
    return &h, err
}

func (c *Client) ClearHistory(ctx context.Context) error {
    return c.doJSON(ctx, "POST", "/history", map[string]any{"clear": true}, nil)
}
