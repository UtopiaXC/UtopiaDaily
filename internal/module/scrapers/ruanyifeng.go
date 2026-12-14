package scrapers

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

const ruanyifengAtomURL = "https://www.ruanyifeng.com/blog/atom.xml"

type RuanyifengScraper struct {
	client *http.Client
}

func NewRuanyifengScraper() *RuanyifengScraper {
	return &RuanyifengScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (r *RuanyifengScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "ruanyifeng_weekly",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (r *RuanyifengScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "only_weekly", Type: "bool", DefaultValue: "false", SortOrder: 1},
		{Key: "max_items", Type: "int", DefaultValue: "15", SortOrder: 2},
	}
}

func (r *RuanyifengScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_blog", DefaultCron: "0 10 * * *", DefaultEnabled: false},
	}
}

func (r *RuanyifengScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.ruanyifeng_weekly.name":                    "阮一峰的网络日志与周刊",
			"module.ruanyifeng_weekly.description":             "订阅阮一峰博客官方 Atom 源获取科技爱好者周刊与技术随笔",
			"module.ruanyifeng_weekly.config.only_weekly.desc": "仅收录科技爱好者周刊",
			"module.ruanyifeng_weekly.config.only_weekly.hint": "开启后仅保留标题包含科技爱好者周刊的期号文章",
			"module.ruanyifeng_weekly.config.max_items.desc":   "每次抓取条数",
			"module.ruanyifeng_weekly.config.max_items.hint":   "单次收录的博文数量上限",
			"module.ruanyifeng_weekly.task.fetch_blog.name":    "抓取博客与周刊",
			"module.ruanyifeng_weekly.task.fetch_blog.desc":    "拉取阮一峰官方 Atom 订阅最新文章",
		},
		"en_US": {
			"module.ruanyifeng_weekly.name":                    "Ruanyifeng Weekly & Blog",
			"module.ruanyifeng_weekly.description":             "Collects Technology Enthusiast Weekly and essays from Ruanyifeng official Atom feed",
			"module.ruanyifeng_weekly.config.only_weekly.desc": "Weekly Issues Only",
			"module.ruanyifeng_weekly.config.only_weekly.hint": "Keep only Technology Enthusiast Weekly digest issues",
			"module.ruanyifeng_weekly.config.max_items.desc":   "Max Items",
			"module.ruanyifeng_weekly.config.max_items.hint":   "Maximum entries collected per run",
			"module.ruanyifeng_weekly.task.fetch_blog.name":    "Fetch Weekly & Blog",
			"module.ruanyifeng_weekly.task.fetch_blog.desc":    "Collect latest posts from Ruanyifeng official Atom feed",
		},
	}
}

func (r *RuanyifengScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	limit := cfg.GetInt("max_items", 15)
	if limit <= 0 {
		limit = 15
	}
	onlyWeekly := cfg.GetBool("only_weekly")
	fetchLimit := limit
	if onlyWeekly {
		fetchLimit = limit * 3
	}
	items, err := FetchFeed(ctx, r.client, ruanyifengAtomURL, defaultScraperUA, "ruanyifeng_weekly", "阮一峰的网络日志", fetchLimit)
	if err != nil {
		return nil, err
	}
	if !onlyWeekly {
		return items, nil
	}
	filtered := make([]module.ScrapedItem, 0, len(items))
	for _, it := range items {
		if strings.Contains(it.Title, "科技爱好者周刊") || strings.Contains(strings.ToLower(it.Title), "weekly") {
			filtered = append(filtered, it)
			if len(filtered) >= limit {
				break
			}
		}
	}
	return filtered, nil
}

func (r *RuanyifengScraper) TestConfig(ctx context.Context, _ module.ConfigAccessor) module.TestResult {
	return TestFeedEndpoint(ctx, r.client, ruanyifengAtomURL, defaultScraperUA, "ruanyifeng_weekly", "阮一峰的网络日志")
}
