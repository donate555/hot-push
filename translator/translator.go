package translator

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/url"
	"strings"
	"time"

	"hotpush-go/config"
)

const baiduURL = "https://fanyi-api.baidu.com/api/trans/vip/translate"

var client = &http.Client{Timeout: 10 * time.Second}

func sign(appid, text, salt, secret string) string {
	h := md5.Sum([]byte(appid + text + salt + secret))
	return fmt.Sprintf("%x", h)
}

// Translate 翻译单条文本，失败返回原文
func Translate(text string) string {
	if text == "" || config.BaiduTranslateAppID() == "" {
		return text
	}
	salt := fmt.Sprintf("%d", rand.Intn(90000)+10000)
	appid := config.BaiduTranslateAppID()
	secret := config.BaiduTranslateSecret()
	params := url.Values{
		"q":     {text},
		"from":  {"en"},
		"to":    {"zh"},
		"appid": {appid},
		"salt":  {salt},
		"sign":  {sign(appid, text, salt, secret)},
	}
	resp, err := client.Get(baiduURL + "?" + params.Encode())
	if err != nil {
		log.Printf("[translate] 失败: %v", err)
		return text
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		TransResult []struct {
			Dst string `json:"dst"`
		} `json:"trans_result"`
	}
	if json.Unmarshal(body, &result) == nil && len(result.TransResult) > 0 {
		return result.TransResult[0].Dst
	}
	return text
}

// TranslateBatch 批量翻译（用换行符合并一次请求）
func TranslateBatch(texts []string) []string {
	if len(texts) == 0 || config.BaiduTranslateAppID() == "" {
		return texts
	}
	combined := strings.Join(texts, "\n")
	salt := fmt.Sprintf("%d", rand.Intn(90000)+10000)
	appid := config.BaiduTranslateAppID()
	secret := config.BaiduTranslateSecret()
	params := url.Values{
		"q":     {combined},
		"from":  {"en"},
		"to":    {"zh"},
		"appid": {appid},
		"salt":  {salt},
		"sign":  {sign(appid, combined, salt, secret)},
	}
	resp, err := client.Get(baiduURL + "?" + params.Encode())
	if err != nil {
		log.Printf("[translate_batch] 失败: %v", err)
		return texts
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result struct {
		TransResult []struct {
			Dst string `json:"dst"`
		} `json:"trans_result"`
	}
	if json.Unmarshal(body, &result) == nil && len(result.TransResult) > 0 {
		out := make([]string, len(result.TransResult))
		for i, r := range result.TransResult {
			out[i] = r.Dst
		}
		return out
	}
	return texts
}
