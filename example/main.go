package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/isfk/comfyui-go"
)

func main() {
	// 命令行参数
	port := flag.String("port", "", "ComfyUI 服务端口（也可通过 COMFYUI_PORT 环境变量设置）")
	flag.Parse()

	// 创建客户端
	var c *comfyui.Client
	if *port != "" {
		c = comfyui.NewClient(comfyui.WithPort(*port))
	} else {
		c = comfyui.NewClient()
	}

	// 1. 读取 workflow.json
	f, err := os.ReadFile("./workflow_api.json")
	if err != nil {
		log.Fatal(err)
	}
	var wf map[string]any
	if err := json.Unmarshal(f, &wf); err != nil {
		log.Fatal(err)
	}

	// 2. 提交任务
	resp, err := c.QueuePrompt(context.Background(), wf, "go-demo")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("prompt_id:", resp.PromptID)

	// 3. 监听 WebSocket
	ws, err := c.WS(context.Background(), "go-demo")
	if err != nil {
		log.Fatal(err)
	}
	defer ws.Close()
	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println("ws:", string(msg))
	}
}
