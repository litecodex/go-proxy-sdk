package ProxySDK

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strconv"
	"strings"

	signature "github.com/sulirlinc/go-signature-sdk"
)

type ProxyServerHttpClient struct {
	BaseUrl    string
	AppID      string
	AppSecret  string
	HttpClient *http.Client
}

// NewProxyHttpClient 创建 ProxyServerHttpClient 实例
func NewProxyServerHttpClient(baseUrl, appID, appSecret string) *ProxyServerHttpClient {
	// baseUrl不能有/结尾
	if strings.HasSuffix(baseUrl, "/") {
		baseUrl = strings.TrimSuffix(baseUrl, "/")
	}
	return &ProxyServerHttpClient{
		BaseUrl:    baseUrl,
		AppID:      appID,
		AppSecret:  appSecret,
		HttpClient: DefaultHttpClient(),
	}
}

// 确保url路径带/前缀
func ensureLeadingSlash(path string) string {
	if !strings.HasPrefix(path, "/") {
		path = "/" + path
	}
	return path
}

func (thiz *ProxyServerHttpClient) Post(sys, path string, data interface{}) (map[string]interface{}, error) {
	postURL := thiz.BaseUrl + ensureLeadingSlash(path)
	appID := thiz.AppID
	appSecret := thiz.AppSecret

	requestData := toMap(data)
	sign, signStr := signature.GenerateSign(requestData, appSecret)
	requestData["sign"] = sign
	jsonData, err := json.Marshal(requestData)
	if err != nil {
		fmt.Println("序列化请求体失败: ", err)
		return nil, err
	}
	request, err := http.NewRequest("POST", postURL, bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Println("构建请求失败: ", err)
		return nil, err
	}
	header := request.Header
	header.Set("Content-Type", "application/json")
	header.Set("X-Sys-Id", appID)
	header.Set("X-Sys", sys)

	// 记录请求详情用于调试
	requestInfo := map[string]interface{}{
		"url":    postURL,
		"method": "POST",
		"headers": map[string]string{
			"Content-Type": "application/json",
			"X-Sys-Id":     appID,
			"X-Sys":        sys,
		},
		"body": string(jsonData),
	}

	// 发起请求
	resp, err := thiz.HttpClient.Do(request)
	if err != nil {
		fmt.Println("调用第三方服务失败",
			"error", err,
			"request", requestInfo)
		return nil, err
	}
	if resp == nil {
		fmt.Println("响应为空",
			"request", requestInfo)
		return nil, err
	}
	if resp.Body != nil {
		defer resp.Body.Close()
	}

	// 读取响应
	rspBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("读取响应失败",
			"error", err,
			"request", requestInfo)
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		// 方案1: 使用格式化字符串
		rspJson := string(rspBytes)
		fmt.Println(fmt.Sprintf("第三方服务返回错误 - URL: %s, Status: %d, RequestBody: %s, ResponseBody: %s",
			postURL, resp.StatusCode, string(jsonData), rspJson))
		// 方案2: 使用JSON格式输出
		requestJson, _ := json.Marshal(requestInfo)
		fmt.Println(fmt.Sprintf("第三方服务返回错误 - Status: %d, Request: %s, Response: %s",
			resp.StatusCode, string(requestJson), rspJson))
		// 方案3: 分别打印各个字段
		fmt.Println("=== 第三方服务调用失败 ===")
		fmt.Println("URL: " + postURL)
		fmt.Println("signStr:", signStr)
		fmt.Println("Status Code: " + strconv.Itoa(resp.StatusCode))
		fmt.Println("Request Body: " + string(jsonData))
		fmt.Println("Response Body: " + rspJson)
		fmt.Println("Headers: X-Sys-Id=" + appID + ", X-Sys=" + sys)
		fmt.Println("========================")
		return nil, err
	}

	var result map[string]interface{}
	err = json.Unmarshal(rspBytes, &result)
	if err != nil {
		fmt.Println("响应数据非json结构")
		return nil, err
	}

	return result, nil
}

func toMap(v interface{}) map[string]interface{} {
	m := make(map[string]interface{})
	val := reflect.ValueOf(v)

	// 如果是指针，取元素
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		panic("ToMap: 参数必须是结构体或结构体指针")
	}

	typ := val.Type()

	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		value := val.Field(i).Interface()
		jsonTag := field.Tag.Get("json")

		val := reflect.ValueOf(value)
		switch val.Kind() {
		case reflect.Struct:
			m[jsonTag] = toMap(value)
			continue
		}

		// 使用 json tag 作为 key，如果不存在则使用字段名
		key := field.Name
		if jsonTag != "" && jsonTag != "-" {
			key = jsonTag
		}
		m[key] = value
	}
	return m
}
