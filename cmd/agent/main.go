package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"strings"
	"syscall"

	"github.com/hanwei/weagent/internal/agent"
	"github.com/hanwei/weagent/internal/config"
	"github.com/hanwei/weagent/internal/db"
	"github.com/hanwei/weagent/internal/handler"
	"github.com/hanwei/weagent/internal/llm"
	"github.com/hanwei/weagent/internal/server"
	"github.com/hanwei/weagent/internal/service"
	"github.com/hanwei/weagent/internal/tools"
	"github.com/hanwei/weagent/internal/tools/builtin"
	"github.com/hanwei/weagent/internal/types"
	"github.com/hanwei/weagent/internal/wework"
)

func main() {
	cfg, err := config.Load("config.yaml")
	if err != nil {
		slog.Error("load config", "error", err)
		os.Exit(1)
	}

	config.SetupLogger(cfg.Log)
	slog.Info("starting WeAgent", "version", cfg.App.Version, "env", cfg.App.Env)

	if err := db.Init("data/weagent.db"); err != nil {
		slog.Error("init database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	weworkClient := wework.NewClient(cfg.WorkWeChat)

	issueSvc := service.NewIssueService(weworkClient)
	promSvc := service.NewPrometheusService()
	k8sSvc := service.NewK8sService()

	toolRegistry := tools.NewRegistry()
	registerBuiltinTools(toolRegistry, weworkClient)
	registerK8sTools(toolRegistry, k8sSvc)

	llmClient := newLLMClientFromDB(cfg)

	agentEngine := agent.NewEngine(llmClient, toolRegistry, agent.Config{
		MaxIterations: cfg.Agent.MaxIterations,
		MaxTokens:     cfg.Agent.MaxTokens,
		MemorySize:    cfg.Agent.MemorySize,
	})

	weworkClient.OnMessage(func(ctx context.Context, msg types.WorkWeChatMessage) error {
		handleWeWorkMessage(ctx, msg, agentEngine, weworkClient, issueSvc)
		return nil
	})

	h := handler.New(issueSvc, promSvc, k8sSvc)

	httpServer := server.NewServer(server.Config{
		Host: cfg.Server.Host,
		Port: cfg.Server.Port,
		Dist: cfg.Frontend.Dist,
	}, agentEngine, toolRegistry, h)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM, syscall.SIGQUIT)

	go func() {
		sig := <-sigCh
		slog.Info("received signal, shutting down", "signal", sig)
		cancel()
	}()

	go func() {
		if err := weworkClient.Run(ctx); err != nil && err != context.Canceled {
			slog.Error("wework client error", "error", err)
		}
	}()

	if err := httpServer.Start(ctx); err != nil && err != context.Canceled {
		slog.Error("http server error", "error", err)
	}

	weworkClient.Stop()
	slog.Info("WeAgent stopped")
}

func handleWeWorkMessage(ctx context.Context, msg types.WorkWeChatMessage, agentEngine *agent.Engine, weworkClient *wework.Client, issueSvc *service.IssueService) {
	text := msg.Content

	// Check if this is a feedback/issue report from a group
	if msg.RoomID != "" && isIssueReport(text) {
		title, desc := parseIssueContent(text)
		issue, err := issueSvc.Create(title, desc, msg.FromUser, msg.RoomID, msg.ID, "medium")
		if err != nil {
			slog.Error("create issue from wework", "error", err)
		} else {
			slog.Info("created issue from group message", "id", issue.ID, "title", title)
			weworkClient.SendMarkdown(ctx, msg.RoomID,
				"✅ 已收到您的问题反馈，已记录到系统。\n\n问题编号：#"+itoa(int(issue.ID))+
					"\n标题："+title+
					"\n状态：待处理")
		}
		return
	}

	defer func() {
		if r := recover(); r != nil {
			slog.Error("panic handling message", "recover", r, "user", msg.FromUser)
			if msg.ReplyID != "" {
				weworkClient.ReplyStreamFinish(ctx, msg.ReplyID, wework.GenerateReqID("stream"), "抱歉，处理出错，请稍后再试。")
			}
		}
	}()

	var finalReply string

	if msg.ReplyID != "" {
		streamID := wework.GenerateReqID("stream")
		weworkClient.ReplyStreamChunk(ctx, msg.ReplyID, streamID, "正在思考，请稍等...")

		stream, err := agentEngine.ProcessMessage(ctx, msg)
		if err != nil {
			slog.Error("process message", "error", err)
			weworkClient.ReplyStreamFinish(ctx, msg.ReplyID, streamID, "抱歉，处理出错，请稍后再试。")
			return
		}

		var buf strings.Builder
		flushBuf := func() {
			if buf.Len() > 0 {
				weworkClient.ReplyStreamChunk(ctx, msg.ReplyID, streamID, buf.String())
				buf.Reset()
			}
		}

		for event := range stream {
			switch event.Type {
			case types.EventThinking:
				buf.WriteString(event.Content)
				if buf.Len() >= 20 {
					flushBuf()
				}
			case types.EventToolCall:
				flushBuf()
				weworkClient.ReplyStreamChunk(ctx, msg.ReplyID, streamID, "\n[调用工具: "+event.Content+"]\n")
			case types.EventToolResult:
				weworkClient.ReplyStreamChunk(ctx, msg.ReplyID, streamID, "[工具返回]\n")
			case types.EventMessage:
				finalReply = event.Content
			case types.EventError:
				slog.Error("agent error", "error", event.Content)
				if finalReply == "" {
					finalReply = "抱歉，处理出错: " + event.Content
				}
			}
		}

		if finalReply == "" {
			if buf.Len() > 0 {
				finalReply = buf.String()
			} else {
				finalReply = "抱歉，暂时无法处理，请稍后再试。"
			}
		}
		weworkClient.ReplyStreamFinish(ctx, msg.ReplyID, streamID, finalReply)
	} else if msg.RoomID != "" {
		stream, err := agentEngine.ProcessMessage(ctx, msg)
		if err != nil {
			slog.Error("process message", "error", err)
			return
		}
		for event := range stream {
			if event.Type == types.EventMessage {
				finalReply = event.Content
			}
		}
		if finalReply != "" {
			weworkClient.SendMarkdown(ctx, msg.RoomID, finalReply)
		}
	} else {
		stream, err := agentEngine.ProcessMessage(ctx, msg)
		if err != nil {
			slog.Error("process message", "error", err)
			return
		}
		for event := range stream {
			if event.Type == types.EventMessage {
				finalReply = event.Content
			}
		}
		if finalReply != "" {
			weworkClient.SendText(ctx, msg.FromUser, finalReply)
		}
	}
}

func isIssueReport(text string) bool {
	t := strings.TrimSpace(text)
	keywords := []string{"反馈", "问题", "bug", "故障", "报错", "求助", "帮忙", "异常"}
	for _, k := range keywords {
		if strings.Contains(t, k) {
			return true
		}
	}
	return false
}

func parseIssueContent(text string) (title, description string) {
	lines := strings.SplitN(text, "\n", 2)
	title = strings.TrimSpace(lines[0])
	if len(title) > 100 {
		title = title[:100]
	}
	if len(lines) > 1 {
		description = strings.TrimSpace(lines[1])
	} else {
		description = title
	}
	return
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [12]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func newLLMClientFromDB(cfg *config.Config) *llm.Client {
	provider := orDefault(db.GetConfig("llm.provider"), cfg.LLM.Provider)
	apiKey := orDefault(db.GetConfig("llm.api_key"), cfg.LLM.APIKey)
	baseURL := orDefault(db.GetConfig("llm.base_url"), cfg.LLM.BaseURL)
	model := orDefault(db.GetConfig("llm.model"), cfg.LLM.Model)

	maxTokens := cfg.LLM.MaxTokens
	if maxTokens == 0 {
		maxTokens = 8192
	}
	temperature := cfg.LLM.Temperature
	if temperature == 0 {
		temperature = 0.7
	}
	timeout := cfg.LLM.Timeout
	if timeout == 0 {
		timeout = 120
	}

	switch provider {
	case "deepseek":
		if k := orDefault(db.GetConfig("llm.deepseek_api_key"), ""); k != "" {
			apiKey = k
		}
		if m := orDefault(db.GetConfig("llm.deepseek_model"), ""); m != "" {
			model = m
		}
		if u := orDefault(db.GetConfig("llm.deepseek_base_url"), ""); u != "" {
			baseURL = u
		}
	case "tongyi":
		if k := orDefault(db.GetConfig("llm.tongyi_api_key"), ""); k != "" {
			apiKey = k
		}
		if m := orDefault(db.GetConfig("llm.tongyi_model"), ""); m != "" {
			model = m
		}
		if u := orDefault(db.GetConfig("llm.tongyi_base_url"), ""); u != "" {
			baseURL = u
		}
	case "anthropic":
		if m := orDefault(db.GetConfig("llm.anthropic_model"), ""); m != "" {
			model = m
		}
	case "ollama":
		if m := orDefault(db.GetConfig("llm.ollama_model"), ""); m != "" {
			model = m
		}
		if u := orDefault(db.GetConfig("llm.ollama_base_url"), ""); u != "" {
			baseURL = u
		}
	case "googleai", "gemini":
		if m := orDefault(db.GetConfig("llm.googleai_model"), ""); m != "" {
			model = m
		}
	}

	return llm.NewClient(llm.Config{
		Provider:    provider,
		APIKey:      apiKey,
		BaseURL:     baseURL,
		Model:       model,
		MaxTokens:   maxTokens,
		Temperature: temperature,
		Timeout:     timeout,
	})
}

func orDefault(val, def string) string {
	if val != "" {
		return val
	}
	return def
}

func registerBuiltinTools(registry *tools.Registry, weworkClient *wework.Client) {
	registry.Register(builtin.NewSendText(weworkClient))
	registry.Register(builtin.NewSendMarkdown(weworkClient))
	registry.Register(builtin.NewGetUserList())
	registry.Register(builtin.NewGetUserDetail())
	registry.Register(builtin.NewCreateTodo())
	registry.Register(builtin.NewQuerySheet())
	registry.Register(builtin.NewNetworkDiagnose())
	slog.Info("registered builtin tools", "count", 7)
}

func registerK8sTools(registry *tools.Registry, k8sSvc *service.K8sService) {
	registry.Register(builtin.NewK8sListPods(k8sSvc))
	registry.Register(builtin.NewK8sListDeployments(k8sSvc))
	registry.Register(builtin.NewK8sListServices(k8sSvc))
	registry.Register(builtin.NewK8sListNodes(k8sSvc))
	slog.Info("registered K8s tools", "count", 4)
}
