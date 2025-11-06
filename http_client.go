package ProxySDK

import (
	"net"
	"net/http"
	"time"
)

// DefaultHttpClient 返回一个带合理超时和连接池配置的生产级默认 http.Client
func DefaultHttpClient() *http.Client {
	transport := &http.Transport{
		// Proxy 从系统环境变量读取，支持 HTTP_PROXY / HTTPS_PROXY 等配置
		//Proxy: http.ProxyFromEnvironment,

		// DialContext 控制 TCP 建连超时和 KeepAlive 配置
		DialContext: (&net.Dialer{
			Timeout:   5 * time.Second,  // TCP 连接超时
			KeepAlive: 60 * time.Second, // TCP 保活周期（减少重连开销）
		}).DialContext,

		// 最大空闲连接数（所有主机总和）
		MaxIdleConns: 500,

		// 每个主机最大空闲连接数（单主机复用能力）
		MaxIdleConnsPerHost: 100,

		// 空闲连接保持时间（超过该时间未使用将关闭）
		IdleConnTimeout: 90 * time.Second,

		// TLS 握手超时（适用于 HTTPS）
		TLSHandshakeTimeout: 5 * time.Second,

		// Expect: 100-continue 超时，防止慢请求阻塞
		ExpectContinueTimeout: 1 * time.Second,

		// 启用 HTTP/2（大多数服务器默认支持）
		ForceAttemptHTTP2: true,
	}

	return &http.Client{
		// Transport 层定义底层连接行为
		Transport: transport,

		// 整个请求生命周期超时（含 DNS、TCP、TLS、传输、读取等）
		// 若上游接口耗时高，可根据 SLA 调整
		Timeout: 30 * time.Second,
	}
}
