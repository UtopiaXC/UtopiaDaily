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

type HackerNewsScraper struct {
	client *http.Client
}

func NewHackerNewsScraper() *HackerNewsScraper {
	return &HackerNewsScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (h *HackerNewsScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "hackernews",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (h *HackerNewsScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "feed_type", Type: "select", DefaultValue: "topstories", Options: []string{"topstories", "beststories", "newstories"}, SortOrder: 1},
		{Key: "min_score", Type: "int", DefaultValue: "30", SortOrder: 2},
		{Key: "max_items", Type: "int", DefaultValue: "20", SortOrder: 3},
	}
}

func (h *HackerNewsScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_stories", DefaultCron: "0 */2 * * *", DefaultEnabled: false},
	}
}

func (h *HackerNewsScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.hackernews.name":                    "Hacker News 科技热点",
			"module.hackernews.description":             "通过 Hacker News 官方 Firebase 开放接口抓取高热度技术资讯",
			"module.hackernews.config.feed_type.desc":   "榜单类型",
			"module.hackernews.config.feed_type.hint":   "选择热门榜 topstories、精选榜 beststories 或最新榜 newstories",
			"module.hackernews.config.min_score.desc":   "最低评分阈值",
			"module.hackernews.config.min_score.hint":   "仅收录赞同分不低于该值的条目",
			"module.hackernews.config.max_items.desc":   "每次抓取条数",
			"module.hackernews.config.max_items.hint":   "单次收录的新闻条目上限",
			"module.hackernews.task.fetch_stories.name": "抓取 HN 榜单",
			"module.hackernews.task.fetch_stories.desc": "拉取 Hacker News 官方榜单热门条目",
		},
		"en_US": {
			"module.hackernews.name":                    "Hacker News",
			"module.hackernews.description":             "Fetches top tech discussions via the official Hacker News Firebase API",
			"module.hackernews.config.feed_type.desc":   "Feed Type",
			"module.hackernews.config.feed_type.hint":   "Select topstories, beststories, or newstories",
			"module.hackernews.config.min_score.desc":   "Minimum Score",
			"module.hackernews.config.min_score.hint":   "Only include stories reaching at least this point score",
			"module.hackernews.config.max_items.desc":   "Max Items",
			"module.hackernews.config.max_items.hint":   "Maximum stories collected per run",
			"module.hackernews.task.fetch_stories.name": "Fetch HN Stories",
			"module.hackernews.task.fetch_stories.desc": "Collect popular stories from Hacker News",
		},
	}
}

type hnItem struct {
	ID          int64  `json:"id"`
	Type        string `json:"type"`
	By          string `json:"by"`
	Title       string `json:"title"`
	Text        string `json:"text"`
	URL         string `json:"url"`
	Score       int    `json:"score"`
	Descendants int    `json:"descendants"`
	Time        int64  `json:"time"`
}

func (h *HackerNewsScraper) fetchStoryIDs(ctx context.Context, feedType string) ([]int64, error) {
	switch feedType {
	case "beststories", "newstories":
	default:
		feedType = "topstories"
	}
	ep := fmt.Sprintf("https://hacker-news.firebaseio.com/v0/%s.json", feedType)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultScraperUA)
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hn api status %d", resp.StatusCode)
	}
	var ids []int64
	if err := json.NewDecoder(resp.Body).Decode(&ids); err != nil {
		return nil, err
	}
	return ids, nil
}

func (h *HackerNewsScraper) fetchItem(ctx context.Context, id int64) (*hnItem, error) {
	ep := fmt.Sprintf("https://hacker-news.firebaseio.com/v0/item/%d.json", id)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, ep, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultScraperUA)
	resp, err := h.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("hn item status %d", resp.StatusCode)
	}
	var item hnItem
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return nil, err
	}
	return &item, nil
}

func (h *HackerNewsScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	feedType := strings.ToLower(strings.TrimSpace(cfg.GetString("feed_type")))
	minScore := cfg.GetInt("min_score", 30)
	maxItems := cfg.GetInt("max_items", 20)
	if maxItems <= 0 {
		maxItems = 20
	}

	ids, err := h.fetchStoryIDs(ctx, feedType)
	if err != nil {
		return nil, err
	}

	scanLimit := maxItems * 3
	if scanLimit > len(ids) {
		scanLimit = len(ids)
	}
	out := make([]module.ScrapedItem, 0, maxItems)
	for _, id := range ids[:scanLimit] {
		it, err := h.fetchItem(ctx, id)
		if err != nil || it == nil || strings.TrimSpace(it.Title) == "" {
			continue
		}
		if it.Score < minScore {
			continue
		}
		extURL := strings.TrimSpace(it.URL)
		if extURL == "" {
			extURL = fmt.Sprintf("https://news.ycombinator.com/item?id=%d", it.ID)
		}
		hnDiscuss := fmt.Sprintf("https://news.ycombinator.com/item?id=%d", it.ID)
		body := strings.TrimSpace(it.Text)
		contentType := "html"
		if body == "" {
			contentType = "markdown"
			body = fmt.Sprintf("**Score**: %d | **Comments**: %d\n\nDiscussion: %s", it.Score, it.Descendants, hnDiscuss)
		}
		summary := fmt.Sprintf("[%d pts | %d comments] %s", it.Score, it.Descendants, TruncateRunes(StripHTMLText(it.Text), 160))
		if strings.TrimSpace(it.Text) == "" {
			summary = fmt.Sprintf("[%d pts | %d comments] %s", it.Score, it.Descendants, it.Title)
		}
		pub := time.Now()
		if it.Time > 0 {
			pub = time.Unix(it.Time, 0)
		}
		out = append(out, module.ScrapedItem{
			Title:       strings.TrimSpace(it.Title),
			Summary:     summary,
			Content:     body,
			ContentType: contentType,
			RenderType:  "raw",
			SourceName:  "Hacker News",
			Author:      it.By,
			ExternalURL: extURL,
			PublishedAt: pub,
			Fingerprint: StableFingerprint("hackernews", fmt.Sprintf("%d", it.ID)),
		})
		if len(out) >= maxItems {
			break
		}
	}
	return out, nil
}

func (h *HackerNewsScraper) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	ids, err := h.fetchStoryIDs(ctx, cfg.GetString("feed_type"))
	if err != nil {
		return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: err.Error()}
	}
	return module.TestResult{
		Success:    true,
		MessageKey: "module.test.ok",
		Detail:     fmt.Sprintf("fetched %d story IDs", len(ids)),
	}
}
