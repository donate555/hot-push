package pusher

import (
	"bytes"
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"strings"
	"time"

	"hotpush-go/config"
)

var client = &http.Client{Timeout: 10 * time.Second}

func randomStr(n int) string {
	const chars = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"
	b := make([]byte, n)
	for i := range b {
		b[i] = chars[rand.Intn(len(chars))]
	}
	return string(b)
}

func getSign() map[string]string {
	timestamp := fmt.Sprintf("%d", time.Now().UnixMilli())
	identify := randomStr(32)
	raw := fmt.Sprintf("%s&%s&%s", timestamp, identify, config.SharexmSecret())
	h := md5.Sum([]byte(raw))
	sign := fmt.Sprintf("%x", h)
	return map[string]string{
		"versionCode":  "0",
		"apiTimestamp": timestamp,
		"apiIdentify":  identify,
		"apiSign":      sign,
	}
}

func doPost(path string, body any, headers map[string]string) ([]byte, error) {
	u := strings.TrimRight(config.SharexmHost(), "/") + path
	data, _ := json.Marshal(body)
	req, err := http.NewRequest("POST", u, bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	log.Printf("[pusher] %s -> %d", u, resp.StatusCode)
	return io.ReadAll(resp.Body)
}

// SendWebhook 推送到单个群
func SendWebhook(token, content string) bool {
	body := map[string]any{
		"markdown":    map[string]string{"content": content + "  \n  "},
		"atOpenIdList": []string{},
	}
	raw, err := doPost("/v1/api/webhook/send-msg", body, map[string]string{
		"accessToken": token,
	})
	if err != nil {
		log.Printf("[pusher] webhook 失败: %v", err)
		return false
	}
	var res struct {
		Status int `json:"status"`
	}
	json.Unmarshal(raw, &res)
	return res.Status == 200
}

// SendToUsers 批量推送给指定用户
func SendToUsers(users []string, content string) bool {
	body := map[string]any{
		"content": func() string {
			b, _ := json.Marshal(map[string]string{"markdown": content})
			return string(b)
		}(),
		"toList":  users,
		"msgType": 42,
	}
	headers := getSign()
	raw, err := doPost("/api/intranet/housekeeper/push", body, headers)
	if err != nil {
		log.Printf("[pusher] 用户推送失败: %v", err)
		return false
	}
	var res struct {
		Code int `json:"code"`
	}
	json.Unmarshal(raw, &res)
	return res.Code == 200
}

// PushToTargets 批量推送到多个群和多个用户
func PushToTargets(content string, webhooks, users []string) bool {
	ok := true
	for _, token := range webhooks {
		if !SendWebhook(token, content) {
			log.Printf("[pusher] 群推送失败: token=%s...", token[:8])
			ok = false
		}
	}
	if len(users) > 0 {
		if !SendToUsers(users, content) {
			log.Printf("[pusher] 用户推送失败: %v", users)
			ok = false
		}
	}
	return ok
}
