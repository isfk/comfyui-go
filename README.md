# comfyui-go

> 本 `SDK` 使用 [KIMI](https://www.kimi.com/) 自动生成

## 安装

```bash
go get github.com/isfk/comfyui-go
```

## 示例
使用示例

- 环境变量

```bash
export COMFYUI_PORT=9999
go run example/main.go
```

- 命令行参数  

```bash
go run example/main.go -port 9999
```

- 默认端口（8188）  

```bash
go run example/main.go
```

如此即可灵活配置端口，无需改动其它文件。

## prompt

```
根据 https://github.com/comfyanonymous/ComfyUI/blob/master/server.py ComfyUI/server.py at master · comfyanonymous/ComfyUI ComfyUI/server.py at master · comfyanonymous/ComfyUI  生成一套 Golang 的 sdk 开发包
```


