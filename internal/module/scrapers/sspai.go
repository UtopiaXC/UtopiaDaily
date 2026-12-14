package scrapers

import (
	"context"
	"net/http"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

const sspaiFeedURL = "https://sspai.com/feed"

type SspaiScraper struct {
	client *http.Client
}

func NewSspaiScraper() *SspaiScraper {
	return &SspaiScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (s *SspaiScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "sspai",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (s *SspaiScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "max_items", Type: "int", DefaultValue: "20", SortOrder: 1},
	}
}

func (s *SspaiScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_articles", DefaultCron: "0 */3 * * *", DefaultEnabled: false},
	}
}

func (s *SspaiScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.sspai.name":                     "少数派精选",
			"module.sspai.description":              "订阅少数派官方公开 RSS 获取数字工具、效率方法与科技评测文章",
			"module.sspai.config.max_items.desc":    "每次抓取条数",
			"module.sspai.config.max_items.hint":    "单次保留的文章条目上限",
			"module.sspai.task.fetch_articles.name": "抓取少数派文章",
			"module.sspai.task.fetch_articles.desc": "从少数派官方 RSS 拉取精选内容",
		},
		"en_US": {
			"module.sspai.name":                     "Sspai Featured",
			"module.sspai.description":              "Collects productivity, apps, and tech lifestyle essays from Sspai official RSS",
			"module.sspai.config.max_items.desc":    "Max Items",
			"module.sspai.config.max_items.hint":    "Maximum articles collected per run",
			"module.sspai.task.fetch_articles.name": "Fetch Sspai Articles",
			"module.sspai.task.fetch_articles.desc": "Fetch latest articles from Sspai official RSS",
		},
	}
}

func (s *SspaiScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	limit := cfg.GetInt("max_items", 20)
	if limit <= 0 {
		limit = 20
	}
	return FetchFeed(ctx, s.client, sspaiFeedURL, defaultScraperUA, "sspai", "少数派", limit)
}

func (s *SspaiScraper) TestConfig(ctx context.Context, _ module.ConfigAccessor) module.TestResult {
	return TestFeedEndpoint(ctx, s.client, sspaiFeedURL, defaultScraperUA, "sspai", "少数派")
}
