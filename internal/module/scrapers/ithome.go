package scrapers

import (
	"context"
	"net/http"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

const ithomeFeedURL = "https://www.ithome.com/rss/"

type ITHomeScraper struct {
	client *http.Client
}

func NewITHomeScraper() *ITHomeScraper {
	return &ITHomeScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (i *ITHomeScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "ithome",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (i *ITHomeScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "max_items", Type: "int", DefaultValue: "20", SortOrder: 1},
	}
}

func (i *ITHomeScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_news", DefaultCron: "0 */1 * * *", DefaultEnabled: false},
	}
}

func (i *ITHomeScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.ithome.name":                  "IT之家科技快讯",
			"module.ithome.description":           "订阅 IT之家官方 RSS 获取软硬件数码与互联网前沿资讯",
			"module.ithome.config.max_items.desc": "每次抓取条数",
			"module.ithome.config.max_items.hint": "单次抓取保留的新闻条数上限",
			"module.ithome.task.fetch_news.name":  "抓取 IT之家资讯",
			"module.ithome.task.fetch_news.desc":  "从 IT之家官方 RSS 获取最新数码科技新闻",
		},
		"en_US": {
			"module.ithome.name":                  "ITHome Tech News",
			"module.ithome.description":           "Collects Chinese tech, software, and gadget news from ITHome official RSS",
			"module.ithome.config.max_items.desc": "Max Items",
			"module.ithome.config.max_items.hint": "Maximum articles retained per run",
			"module.ithome.task.fetch_news.name":  "Fetch ITHome News",
			"module.ithome.task.fetch_news.desc":  "Collect latest news from ITHome official RSS",
		},
	}
}

func (i *ITHomeScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	limit := cfg.GetInt("max_items", 20)
	if limit <= 0 {
		limit = 20
	}
	return FetchFeed(ctx, i.client, ithomeFeedURL, defaultScraperUA, "ithome", "IT之家", limit)
}

func (i *ITHomeScraper) TestConfig(ctx context.Context, _ module.ConfigAccessor) module.TestResult {
	return TestFeedEndpoint(ctx, i.client, ithomeFeedURL, defaultScraperUA, "ithome", "IT之家")
}
