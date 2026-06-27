package builtin

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"strings"
	"time"

	"github.com/hanwei/weagent/internal/tools"
)

type NetworkDiagnose struct{}

func NewNetworkDiagnose() tools.Tool {
	return &NetworkDiagnose{}
}

func (n *NetworkDiagnose) Name() string {
	return "network_diagnose"
}

func (n *NetworkDiagnose) Description() string {
	return "网络诊断工具，支持 HTTP 连通性检测和 DNS 解析"
}

func (n *NetworkDiagnose) Parameters() json.RawMessage {
	return json.RawMessage(`{
		"type": "object",
		"properties": {
			"url": {
				"type": "string",
				"description": "要检测的 URL（如 https://restapi.amap.com/v3/weather）"
			},
			"hostname": {
				"type": "string",
				"description": "要 DNS 解析的主机名（如 restapi.amap.com）"
			}
		}
	}`)
}

func (n *NetworkDiagnose) Execute(ctx context.Context, args json.RawMessage) (string, error) {
	var params struct {
		URL      string `json:"url"`
		Hostname string `json:"hostname"`
	}
	if err := json.Unmarshal(args, &params); err != nil {
		return "", fmt.Errorf("invalid args: %w", err)
	}

	var b strings.Builder

	if params.Hostname != "" {
		b.WriteString("### DNS 解析\n\n")
		ips, err := net.DefaultResolver.LookupHost(ctx, params.Hostname)
		if err != nil {
			fmt.Fprintf(&b, "DNS 解析失败: %v\n\n", err)
		} else {
			fmt.Fprintf(&b, "主机名: %s\n", params.Hostname)
			fmt.Fprintf(&b, "IP 地址:\n")
			for _, ip := range ips {
				fmt.Fprintf(&b, "  - %s\n", ip)
			}
			b.WriteString("\n")
		}
	}

	if params.URL != "" {
		b.WriteString("### HTTP 连通性检测\n\n")
		fmt.Fprintf(&b, "目标: %s\n\n", params.URL)

		client := &http.Client{
			Timeout: 10 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 3 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		}

		start := time.Now()
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, params.URL, nil)
		if err != nil {
			fmt.Fprintf(&b, "请求创建失败: %v\n", err)
			return b.String(), nil
		}

		resp, err := client.Do(req)
		elapsed := time.Since(start)

		if err != nil {
			fmt.Fprintf(&b, "连接失败: %v\n\n", err)
			b.WriteString("可能原因：\n")
			b.WriteString("1. DNS 解析失败\n")
			b.WriteString("2. 网络不通 / 防火墙拦截\n")
			b.WriteString("3. 目标服务不可用\n")
			b.WriteString("4. HTTPS 证书问题\n")
			return b.String(), nil
		}
		defer resp.Body.Close()

		fmt.Fprintf(&b, "状态码: %d %s\n", resp.StatusCode, resp.Status)
		fmt.Fprintf(&b, "响应时间: %v\n", elapsed)
		fmt.Fprintf(&b, "Content-Type: %s\n", resp.Header.Get("Content-Type"))
		fmt.Fprintf(&b, "Content-Length: %d\n", resp.ContentLength)

		if resp.StatusCode >= 200 && resp.StatusCode < 400 {
			b.WriteString("\n✅ 连接正常\n")
		} else if resp.StatusCode >= 400 && resp.StatusCode < 500 {
			b.WriteString("\n⚠️ 客户端错误（4xx），检查请求参数或认证\n")
		} else if resp.StatusCode >= 500 {
			b.WriteString("\n❌ 服务端错误（5xx），目标服务可能异常\n")
		}
	}

	if params.URL == "" && params.Hostname == "" {
		return "请提供 url 或 hostname 参数", nil
	}

	return b.String(), nil
}
