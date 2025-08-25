package comfyui

import "context"

func (c *Client) QueuePrompt(ctx context.Context, workflow map[string]any, clientID string) (*PromptResponse, error) {
    req := PromptRequest{Prompt: workflow, ClientID: clientID}
    var resp PromptResponse
    if err := c.doJSON(ctx, "POST", "/prompt", &req, &resp); err != nil {
        return nil, err
    }
    return &resp, nil
}
