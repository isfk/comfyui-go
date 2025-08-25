package comfyui

import (
    "context"
    "fmt"
    "io"
    "net/http"
)

func (c *Client) ViewImage(ctx context.Context, filename, subfolder, typ string) (io.ReadCloser, error) {
    req, _ := http.NewRequestWithContext(ctx, "GET",
        fmt.Sprintf("%s/view?filename=%s&subfolder=%s&type=%s",
            c.baseURL, filename, subfolder, typ), nil)
    resp, err := c.http.Do(req)
    if err != nil {
        return nil, err
    }
    if resp.StatusCode >= 300 {
        resp.Body.Close()
        return nil, fmt.Errorf("comfyui: view image failed %d", resp.StatusCode)
    }
    return resp.Body, nil
}
