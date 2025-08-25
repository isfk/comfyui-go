package comfyui

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
)

func (c *Client) UploadImage(ctx context.Context, imagePath, typ string) error {
	return c.upload(ctx, "image", imagePath, typ)
}
func (c *Client) UploadMask(ctx context.Context, imagePath, typ string) error {
	return c.upload(ctx, "mask", imagePath, typ)
}

func (c *Client) upload(ctx context.Context, endpoint, filePath, typ string) error {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	fw, _ := w.CreateFormFile("image", filepath.Base(filePath))
	f, err := os.Open(filePath)
	if err != nil {
		return err
	}
	io.Copy(fw, f)
	f.Close()
	w.WriteField("type", typ)
	w.Close()

	req, _ := http.NewRequestWithContext(ctx, "POST",
		fmt.Sprintf("%s/upload/%s", c.baseURL, endpoint), &buf)
	req.Header.Set("Content-Type", w.FormDataContentType())
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("comfyui: upload failed %d", resp.StatusCode)
	}
	return nil
}
