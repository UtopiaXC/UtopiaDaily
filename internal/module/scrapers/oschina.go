package scrapers

import (
	"context"
	"net/http"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

const oschinaFeedURL = "https://www.oschina.net/news/rss"

type OSChinaScraper struct {
	client *http.Client
}

func NewOSChinaScraper() *OSChinaScraper {
	return &OSChinaScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (o *OSChinaScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "oschina_news",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (o *OSChinaScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "max_items", Type: "int", DefaultValue: "20", SortOrder: 1},
	}
}

func (o *OSChinaScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_news", DefaultCron: "0 */2 * * *", DefaultEnabled: false},
	}
}

func (o *OSChinaScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.oschina_news.name":                  "开源中国资讯",
			"module.oschina_news.description":           "订阅开源中国官方新闻 RSS 获取开源社区动态与软件发布信息",
			"module.oschina_news.config.max_items.desc": "每次抓取条数",
			"module.oschina_news.config.max_items.hint": "单次抓取保留的新闻数量上限",
			"module.oschina_news.task.fetch_news.name":  "抓取开源资讯",
			"module.oschina_news.task.fetch_news.desc":  "从开源中国官方 RSS 拉取最新资讯",
		},
		"en_US": {
			"module.oschina_news.name":                  "OSChina News",
			"module.oschina_news.description":           "Collects Chinese open source community news and releases from OSChina RSS",
			"module.oschina_news.config.max_items.desc": "Max Items",
			"module.oschina_news.config.max_items.hint": "Maximum news items retained per run",
			"module.oschina_news.task.fetch_news.name":  "Fetch OSChina News",
			"module.oschina_news.task.fetch_news.desc":  "Collect latest news from OSChina official RSS",
		},
	}
}

func (o *OSChinaScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	limit := cfg.GetInt("max_items", 20)
	if limit <= 0 {
		limit = 20
	}
	return FetchFeed(ctx, o.client, oschinaFeedURL, defaultScraperUA, "oschina_news", "开源中国", limit)
}

func (o *OSChinaScraper) TestConfig(ctx context.Context, _ module.ConfigAccessor) module.TestResult {
	return TestFeedEndpoint(ctx, o.client, oschinaFeedURL, defaultScraperUA, "oschina_news", "开源中国")
}
