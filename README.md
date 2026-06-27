# WeAgent

一个基于 Go 语言开发的企业微信智能机器人 Agent 系统，通过 WebSocket 长连接对接企业微信，支持内置工具与自定义工具的动态扩展。

## 架构概览

```
┌─────────────────────────────────────────────────────────────┐
│                         WeAgent                              │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌──────────┐   │
│  │ WeWork   │  │  Agent   │  │   LLM    │  │  Tools   │   │
│  │ WebSocket│◄─┤  Engine  │◄─┤  Client  │◄─┤ Registry │   │
│  │  Client  │  │ (Graph)  │  │(Multi-   │  │(Pluggable│   │
│  │          │  │  ReAct   │  │  Model)  │  │   Interface)  │
│  └──────────┘  └──────────┘  └──────────┘  └──────────┘   │
│       │                                                     │
│       ▼                                                     │
│  ┌──────────┐                                              │
│  │   HTTP   │◄──── Web / App                                │
│  │  Server  │                                              │
│  └──────────┘                                              │
└─────────────────────────────────────────────────────────────┘
```

## 快速开始

### 前置条件

- Go 1.21+
- Node.js 18+ (前端开发)
- 企业微信智能机器人 BotID & Secret

### 1. 配置

```bash
cp config.yaml config.local.yaml
# 编辑 config.local.yaml 填入你的配置
# 或使用环境变量:
export WEAGENT_LLM_API_KEY=sk-xxx
export WEAGENT_WEWORK_BOT_ID=your_bot_id
export WEAGENT_WEWORK_SECRET=your_bot_secret
```

### 2. 运行后端

```bash
make run
# 或
go run ./cmd/agent
```

### 3. 运行前端（开发模式）

```bash
cd frontend
npm install
npm run dev
```

### 4. 访问

- 前端界面: http://localhost:5173
- API 服务: http://localhost:8080
- 健康检查: http://localhost:8080/api/health

## 项目结构

```
WeAgent/
├── cmd/agent/           # 主程序入口
│   └── main.go
├── internal/
│   ├── config/          # 配置管理 (viper)
│   ├── wework/          # 企业微信 WebSocket 客户端
│   ├── agent/           # Agent 推理引擎 (ReAct)
│   ├── llm/             # 大模型客户端 (OpenAI-compatible)
│   ├── tools/           # 工具系统接口 + 注册中心
│   │   └── builtin/     # 内置工具库
│   └── server/          # HTTP API 服务
├── frontend/            # Vue 3 前端
│   ├── src/
│   │   ├── views/       # 页面组件
│   │   ├── components/  # 通用组件
│   │   ├── stores/      # Pinia 状态管理
│   │   ├── api/         # API 客户端
│   │   └── router/      # 路由
│   └── ...
├── config.yaml          # 配置文件模板
├── Makefile             # 构建脚本
├── Dockerfile           # Docker 镜像
└── docker-compose.yaml  # Docker 编排
```

## 核心功能

### 企业微信对接
- WebSocket 长连接模式，无需公网域名
- 自动心跳检测与断线重连
- 支持文本、Markdown 消息收发

### 智能推理
- ReAct（Reasoning + Acting）推理循环
- 流式输出，实时展现思考过程
- 多模型支持（OpenAI、DeepSeek、通义千问等）

### 工具系统
- 标准 Tool Interface，插拔式注册
- 内置工具：消息推送、通讯录查询、待办管理
- 自定义工具：实现接口即可注入

### 前端特性
- 科技感 UI，5 种主题（霓虹、黑客帝国、深海蓝、极光、赛博朋克）
- AI 对话 + 思考过程可视化
- 工具管理与扩展界面
- 用户管理模块

## 配置说明

| 配置项 | 环境变量 | 说明 |
|--------|----------|------|
| `wework.bot_id` | `WEAGENT_WEWORK_BOT_ID` | 企业微信机器人 ID |
| `wework.secret` | `WEAGENT_WEWORK_SECRET` | 企业微信机器人密钥 |
| `llm.api_key` | `WEAGENT_LLM_API_KEY` | LLM API 密钥 |
| `llm.base_url` | `WEAGENT_LLM_BASE_URL` | LLM API 地址 |
| `llm.model` | `WEAGENT_LLM_MODEL` | 模型名称 |
| `server.port` | `WEAGENT_SERVER_PORT` | HTTP 服务端口 |

## 自定义工具开发

实现 `Tool` 接口即可注册自定义工具：

```go
package mytools

import (
    "context"
    "encoding/json"
    "github.com/hanwei/weagent/internal/tools"
)

type WeatherTool struct{}

func (w *WeatherTool) Name() string { return "get_weather" }
func (w *WeatherTool) Description() string { return "查询天气信息" }
func (w *WeatherTool) Parameters() json.RawMessage {
    return json.RawMessage(`{
        "type": "object",
        "properties": {
            "city": {"type": "string", "description": "城市名"}
        },
        "required": ["city"]
    }`)
}
func (w *WeatherTool) Execute(ctx context.Context, args json.RawMessage) (string, error) {
    var params struct { City string `json:"city"` }
    json.Unmarshal(args, &params)
    return fmt.Sprintf("%s 的天气是晴天，25°C", params.City), nil
}

// 注册：registry.Register(&WeatherTool{})
```

## Docker 部署

```bash
# 构建并启动
docker-compose up -d

# 查看日志
docker-compose logs -f
```

## 开发计划

- [x] 项目初始化与核心架构
- [x] 企业微信 WebSocket 对接
- [x] LLM 多模型集成
- [x] ReAct 推理引擎
- [x] 工具系统与注册中心
- [x] 内置工具库
- [x] HTTP API 服务
- [x] Vue 3 前端
- [ ] 单元测试 (覆盖率 > 60%)
- [ ] CI/CD 流水线
- [ ] 更多企业微信 API 工具
- [ ] 管理后台仪表盘
