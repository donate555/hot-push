package dedup

import (
	"crypto/md5"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"sync"

	"hotpush-go/config"
	"hotpush-go/sources"
)

var (
	mu    sync.Mutex
	cache map[string]map[string]bool // source_id -> set of hashes
)

func load() {
	cache = make(map[string]map[string]bool)
	data, err := os.ReadFile(config.DedupFile())
	if err != nil {
		return
	}
	// 存储格式：map[source_id][]string (hash 列表)
	var raw map[string][]string
	if json.Unmarshal(data, &raw) == nil {
		for k, v := range raw {
			cache[k] = make(map[string]bool, len(v))
			for _, h := range v {
				cache[k][h] = true
			}
		}
	}
}

func save() {
	raw := make(map[string][]string, len(cache))
	for k, v := range cache {
		hashes := make([]string, 0, len(v))
		for h := range v {
			hashes = append(hashes, h)
		}
		raw[k] = hashes
	}
	data, _ := json.MarshalIndent(raw, "", "  ")
	if err := os.WriteFile(config.DedupFile(), data, 0644); err != nil {
		log.Printf("[dedup] 保存失败: %v", err)
	}
}

func hash(item sources.Item) string {
	h := md5.Sum([]byte(item.Title + item.URL))
	return fmt.Sprintf("%x", h)
}

// ensureLoaded 确保缓存已加载（懒加载，config 必须已初始化）
func ensureLoaded() {
	if cache == nil {
		load()
	}
}

// FilterNew 过滤出未推送过的条目
func FilterNew(sourceID string, items []sources.Item) []sources.Item {
	mu.Lock()
	defer mu.Unlock()
	ensureLoaded()
	set, ok := cache[sourceID]
	if !ok {
		set = make(map[string]bool)
		cache[sourceID] = set
	}
	var newItems []sources.Item
	for _, item := range items {
		h := hash(item)
		if !set[h] {
			newItems = append(newItems, item)
		}
	}
	return newItems
}

// MarkSent 标记条目已推送
func MarkSent(sourceID string, items []sources.Item) {
	mu.Lock()
	defer mu.Unlock()
	if cache[sourceID] == nil {
		cache[sourceID] = make(map[string]bool)
	}
	for _, item := range items {
		cache[sourceID][hash(item)] = true
	}
	save()
}
