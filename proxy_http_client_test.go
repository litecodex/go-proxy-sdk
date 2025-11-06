package ProxySDK

import (
	"fmt"
	"testing"
)

func TestProxyHttpClient(t *testing.T) {
	baseUrl := ""
	path := ""
	appID := ""
	appSecret := ""
	sys := ""

	proxyClient := NewProxyServerHttpClient(baseUrl, appID, appSecret)

	type WsMessageRequest struct {
		ID          int64  `json:"id"`
		RequestId   string `json:"requestId"`
		ReceiverId  uint64 `json:"receiverId"`
		Data        string `json:"data"`
		NoticeType  string `json:"noticeType"`
		Persistence bool   `json:"persistence"`
	}

	rsp, _ := proxyClient.Post(sys, path, &WsMessageRequest{
		ID:          1234,
		RequestId:   "test|12345",
		ReceiverId:  77518866,
		Data:        "{\"notifyURL\":\"111\"}",
		NoticeType:  "agc",
		Persistence: true,
	})
	fmt.Println(rsp)
}
