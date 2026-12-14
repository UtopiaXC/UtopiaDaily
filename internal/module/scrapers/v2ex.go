package scrapers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type V2EXScraper struct {
	client *http.Client
}

func NewV2EXScraper() *V2EXScraper {
	return &V2EXScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (v *V2EXScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "v2ex_hot",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (v *V2EXScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "mode", Type: "select", DefaultValue: "hot", Options: []string{"hot", "latest", "both"}, SortOrder: 1},
		{Key: "max_items", Type: "int", DefaultValue: "20", SortOrder: 2},
	}
}

func (v *V2EXScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_topics", DefaultCron: "0 */2 * * *", DefaultEnabled: false},
	}
}

func (v *V2EXScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.v2ex_hot.name":                   "V2EX 技术社区热门",
			"module.v2ex_hot.description":            "通过 V2EX 官方公开 JSON 接口获取热门与最新技术讨论话题",
			"module.v2ex_hot.config.mode.desc":       "拉取榜单类型",
			"module.v2ex_hot.config.mode.hint":       "选择仅抓取全站热门主题、最新主题或同时抓取",
			"module.v2ex_hot.config.max_items.desc":  "每次抓取条数",
			"module.v2ex_hot.config.max_items.hint":  "单次保留的社区话题数量上限",
			"module.v2ex_hot.task.fetch_topics.name": "抓取 V2EX 话题",
			"module.v2ex_hot.task.fetch_topics.desc": "拉取 V2EX 热门及最新讨论帖",
		},
		"en_US": {
			"module.v2ex_hot.name":                   "V2EX Community Hot",
			"module.v2ex_hot.description":            "Collects trending and latest tech discussions from V2EX public JSON API",
			"module.v2ex_hot.config.mode.desc":       "Feed Mode",
			"module.v2ex_hot.config.mode.hint":       "Select hot topics, latest topics, or both",
			"module.v2ex_hot.config.max_items.desc":  "Max Items",
			"module.v2ex_hot.config.max_items.hint":  "Maximum topics returned per run",
			"module.v2ex_hot.task.fetch_topics.name": "Fetch V2EX Topics",
			"module.v2ex_hot.task.fetch_topics.desc": "Collect hot and latest discussions from V2EX",
		},
	}
}

type v2exTopic struct {
	ID              int64  `json:"id"`
	Title           string `json:"title"`
	URL             string `json:"url"`
	Content         string `json:"content"`
	ContentRendered string `json:"content_rendered"`
	Replies         int    `json:"replies"`
	Created         int64  `json:"created"`
	Node            struct {
		Title string `json:"title"`
		Name  string `json:"name"`
	} `json:"node"`
	Member struct {
		Username string `json:"username"`
	} `json:"member"`
}

func (v *V2EXScraper) fetchEndpoint(ctx context.Context, endpoint string) ([]v2exTopic, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultScraperUA)
	req.Header.Set("Accept", "application/json")
	resp, err := v.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("v2ex api status %d", resp.StatusCode)
	}
	var topics []v2exTopic
	if err := json.NewDecoder(resp.Body).Decode(&topics); err != nil {
		return nil, err
	}
	return topics, nil
}

func (v *V2EXScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	mode := strings.ToLower(strings.TrimSpace(cfg.GetString("mode")))
	if mode == "" {
		mode = "hot"
	}
	limit := cfg.GetInt("max_items", 20)
	if limit <= 0 {
		limit = 20
	}

	endpoints := []string{}
	if mode == "hot" || mode == "both" {
		endpoints = append(endpoints, "https://www.v2ex.com/api/topics/hot.json")
	}
	if mode == "latest" || mode == "both" {
		endpoints = append(endpoints, "https://www.v2ex.com/api/topics/latest.json")
	}

	seen := make(map[int64]bool)
	var out []module.ScrapedItem
	for _, ep := range endpoints {
		topics, err := v.fetchEndpoint(ctx, ep)
		if err != nil {
			return nil, err
		}
		for _, tp := range topics {
			if seen[tp.ID] {
				continue
			}
			seen[tp.ID] = true
			nodeLabel := strings.TrimSpace(tp.Node.Title)
			if nodeLabel == "" {
				nodeLabel = tp.Node.Name
			}
			content := strings.TrimSpace(tp.ContentRendered)
			contentType := "html"
			if content == "" {
				content = strings.TrimSpace(tp.Content)
				contentType = "markdown"
			}
			plain := StripHTMLText(content)
			summary := fmt.Sprintf("[%s | %d 回复] %s", nodeLabel, tp.Replies, TruncateRunes(plain, 180))
			if plain == "" {
				summary = fmt.Sprintf("[%s | %d 回复] %s", nodeLabel, tp.Replies, tp.Title)
			}
			pub := time.Now()
			if tp.Created > 0 {
				pub = time.Unix(tp.Created, 0)
			}
			out = append(out, module.ScrapedItem{
				Title:       strings.TrimSpace(tp.Title),
				Summary:     strings.TrimSpace(summary),
				Content:     content,
				ContentType: contentType,
				RenderType:  "raw",
				SourceName:  "V2EX",
				Author:      tp.Member.Username,
				ExternalURL: strings.TrimSpace(tp.URL),
				PublishedAt: pub,
				Fingerprint: StableFingerprint("v2ex_hot", fmt.Sprintf("%d", tp.ID)),
			})
			if len(out) >= limit {
				return out, nil
			}
		}
	}
	return out, nil
}

func (v *V2EXScraper) TestConfig(ctx context.Context, _ module.ConfigAccessor) module.TestResult {
	topics, err := v.fetchEndpoint(ctx, "https://www.v2ex.com/api/topics/hot.json")
	if err != nil {
		return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: err.Error()}
	}
	return module.TestResult{
		Success:    true,
		MessageKey: "module.test.ok",
		Detail:     fmt.Sprintf("fetched %d topics", len(topics)),
	}
}
