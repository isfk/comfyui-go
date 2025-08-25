package comfyui

type PromptRequest struct {
    Prompt   map[string]any `json:"prompt"`
    ClientID string         `json:"client_id,omitempty"`
}

type PromptResponse struct {
    PromptID string `json:"prompt_id"`
}

type QueueResp struct {
    QueueRunning []any `json:"queue_running"`
    QueuePending []any `json:"queue_pending"`
}

type HistoryItem map[string]struct {
    Outputs map[string]any `json:"outputs"`
}

type SystemStats struct {
    System struct {
        OS      string `json:"os"`
        Python  string `json:"python_version"`
        Devices []struct {
            Name string `json:"name"`
            VRAM int    `json:"vram_total"`
        } `json:"devices"`
    } `json:"system"`
}
