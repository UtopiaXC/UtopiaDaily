package scrapers

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type RSSFeedScraper struct {
	client *http.Client
}

func NewRSSFeedScraper() *RSSFeedScraper {
	return &RSSFeedScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *RSSFeedScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "rss_feed",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (s *RSSFeedScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "feed_urls", Type: "array", DefaultItems: []string{}, SortOrder: 1},
		{Key: "max_items_per_feed", Type: "int", DefaultValue: "15", SortOrder: 2},
		{Key: "user_agent", Type: "string", DefaultValue: defaultScraperUA, SortOrder: 3},
	}
}

func (s *RSSFeedScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_feeds", DefaultCron: "0 */2 * * *", DefaultEnabled: false},
	}
}

func (s *RSSFeedScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.rss_feed.name":                           "通用 RSS 与 Atom 订阅",
			"module.rss_feed.description":                    "支持任意合法公开的 RSS 2.0 与 Atom 订阅链接抓取",
			"module.rss_feed.config.feed_urls.desc":          "订阅源地址列表",
			"module.rss_feed.config.feed_urls.hint":          "添加完整 HTTP 或 HTTPS 格式的 RSS 或 Atom 订阅链接",
			"module.rss_feed.config.max_items_per_feed.desc": "单源最大抓取条数",
			"module.rss_feed.config.max_items_per_feed.hint": "每个订阅源单次最多采集的文章数",
			"module.rss_feed.config.user_agent.desc":         "User-Agent",
			"module.rss_feed.config.user_agent.hint":         "抓取订阅源时携带的请求客户端标识",
			"module.rss_feed.task.fetch_feeds.name":          "拉取订阅更新",
			"module.rss_feed.task.fetch_feeds.desc":          "拉取已配置的所有 RSS 与 Atom 订阅最新文章",
		},
		"en_US": {
			"module.rss_feed.name":                           "Universal RSS & Atom",
			"module.rss_feed.description":                    "Collects updates from arbitrary public RSS 2.0 and Atom feed URLs",
			"module.rss_feed.config.feed_urls.desc":          "Feed URLs",
			"module.rss_feed.config.feed_urls.hint":          "Add full HTTP or HTTPS RSS and Atom subscription URLs",
			"module.rss_feed.config.max_items_per_feed.desc": "Max Items per Feed",
			"module.rss_feed.config.max_items_per_feed.hint": "Upper limit of items parsed per feed URL",
			"module.rss_feed.config.user_agent.desc":         "User-Agent",
			"module.rss_feed.config.user_agent.hint":         "HTTP User-Agent sent when requesting feeds",
			"module.rss_feed.task.fetch_feeds.name":          "Fetch Feed Updates",
			"module.rss_feed.task.fetch_feeds.desc":          "Collect latest entries across all configured RSS and Atom feeds",
		},
	}
}

func (s *RSSFeedScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	urls := cfg.GetStringSlice("feed_urls")
	if len(urls) == 0 {
		return nil, nil
	}
	limit := cfg.GetInt("max_items_per_feed", 15)
	if limit <= 0 {
		limit = 15
	}
	ua := cfg.GetString("user_agent")

	var out []module.ScrapedItem
	var lastErr error
	for _, rawURL := range urls {
		u := strings.TrimSpace(rawURL)
		if u == "" {
			continue
		}
		items, err := FetchFeed(ctx, s.client, u, ua, "rss_feed", "", limit)
		if err != nil {
			lastErr = err
			continue
		}
		out = append(out, items...)
	}
	if len(out) == 0 && lastErr != nil {
		return nil, lastErr
	}
	return out, nil
}

func (s *RSSFeedScraper) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	urls := cfg.GetStringSlice("feed_urls")
	if len(urls) == 0 {
		return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: "no feed_urls configured"}
	}
	ua := cfg.GetString("user_agent")
	for _, u := range urls {
		trimmed := strings.TrimSpace(u)
		if trimmed != "" {
			return TestFeedEndpoint(ctx, s.client, trimmed, ua, "rss_feed", "")
		}
	}
	return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: fmt.Sprintf("invalid feed urls")}
}
