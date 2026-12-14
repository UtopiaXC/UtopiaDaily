package scrapers

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	xhtml "golang.org/x/net/html"
)

const defaultForeverBlogFeedURL = "https://www.foreverblog.cn/feeds.html"

type ForeverBlogScraper struct {
	client *http.Client
}

func NewForeverBlogScraper() *ForeverBlogScraper {
	return &ForeverBlogScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (f *ForeverBlogScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "foreverblog",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (f *ForeverBlogScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "feed_url", Type: "string", DefaultValue: defaultForeverBlogFeedURL, SortOrder: 1},
		{Key: "max_items", Type: "int", DefaultValue: "20", SortOrder: 2},
	}
}

func (f *ForeverBlogScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_blogs", DefaultCron: "0 */3 * * *", DefaultEnabled: false},
	}
}

func (f *ForeverBlogScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.foreverblog.name":                  "十年之约签约博客",
			"module.foreverblog.description":           "聚合独立中文博客联盟十年之约官网最新文章列表更新动态",
			"module.foreverblog.config.feed_url.desc":  "官方文章列表地址",
			"module.foreverblog.config.feed_url.hint":  "默认抓取 https://www.foreverblog.cn/feeds.html，同时兼容官方 XML 订阅链接",
			"module.foreverblog.config.max_items.desc": "每次抓取条数",
			"module.foreverblog.config.max_items.hint": "单次采集的博客更新文章数量上限",
			"module.foreverblog.task.fetch_blogs.name": "抓取十年之约动态",
			"module.foreverblog.task.fetch_blogs.desc": "获取十年之约最新签约独立博客发文",
		},
		"en_US": {
			"module.foreverblog.name":                  "ForeverBlog Chinese Indie Blogs",
			"module.foreverblog.description":           "Collects latest posts from Chinese independent bloggers on ForeverBlog feeds page",
			"module.foreverblog.config.feed_url.desc":  "Official Feeds URL",
			"module.foreverblog.config.feed_url.hint":  "Defaults to https://www.foreverblog.cn/feeds.html and also supports XML feeds",
			"module.foreverblog.config.max_items.desc": "Max Items",
			"module.foreverblog.config.max_items.hint": "Maximum blog entries retained per run",
			"module.foreverblog.task.fetch_blogs.name": "Fetch Indie Blogs",
			"module.foreverblog.task.fetch_blogs.desc": "Collect recent posts from ForeverBlog feeds page",
		},
	}
}

func (f *ForeverBlogScraper) resolveFeedURL(cfg module.ConfigAccessor) string {
	u := strings.TrimSpace(cfg.GetString("feed_url"))
	if u == "" || u == "https://www.foreverblog.cn/feeds.xml" {
		return defaultForeverBlogFeedURL
	}
	return u
}

func collectNodeText(n *xhtml.Node) string {
	if n == nil {
		return ""
	}
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(cur *xhtml.Node) {
		if cur.Type == xhtml.ElementNode && (cur.Data == "script" || cur.Data == "style" || cur.Data == "fb-ic") {
			return
		}
		if cur.Type == xhtml.TextNode {
			b.WriteString(cur.Data)
		}
		for c := cur.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(b.String(), " "))
}

func findFirstChildTag(parent *xhtml.Node, tagName string) *xhtml.Node {
	if parent == nil {
		return nil
	}
	for c := parent.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == xhtml.ElementNode && c.Data == tagName {
			return c
		}
	}
	return nil
}

func ParseForeverBlogHTML(data []byte, maxItems int) ([]module.ScrapedItem, error) {
	doc, err := xhtml.Parse(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse foreverblog html: %w", err)
	}

	rows := findAllByClass(doc, "feed-row")
	out := make([]module.ScrapedItem, 0, len(rows))
	for _, row := range rows {
		articleWrap := findFirstByClass(row, "feed-row__article")
		if articleWrap == nil {
			continue
		}
		linkNode := findFirstChildTag(articleWrap, "a")
		if linkNode == nil {
			continue
		}
		title := collectNodeText(linkNode)
		extURL := strings.TrimSpace(getAttr(linkNode, "href"))
		if title == "" && extURL == "" {
			continue
		}
		if title == "" {
			title = extURL
		}

		pNode := findFirstChildTag(articleWrap, "p")
		summary := collectNodeText(pNode)

		var author string
		if blogDiv := findFirstByClass(articleWrap, "feed-row__blog"); blogDiv != nil {
			if blogLink := findFirstChildTag(blogDiv, "a"); blogLink != nil {
				author = collectNodeText(blogLink)
			}
		}

		var topics []string
		if cat := strings.TrimSpace(getAttr(row, "data-category")); cat != "" {
			topics = append(topics, cat)
		}
		if topicsSpan := findFirstByClass(articleWrap, "feed-row__topics"); topicsSpan != nil {
			for _, lblNode := range findAllByClass(topicsSpan, "topic-label") {
				if lbl := collectNodeText(lblNode); lbl != "" {
					seen := false
					for _, existing := range topics {
						if existing == lbl {
							seen = true
							break
						}
					}
					if !seen {
						topics = append(topics, lbl)
					}
				}
			}
		}

		timeNode := findFirstChildTag(row, "time")
		pubTime := ParseFeedDate(collectNodeText(timeNode))

		var media []module.ScrapedMedia
		if shotNode := findFirstByClass(row, "feed-row__shot"); shotNode != nil {
			if imgNode := findFirstTag(shotNode, "img"); imgNode != nil {
				if src := strings.TrimSpace(getAttr(imgNode, "src")); src != "" {
					media = []module.ScrapedMedia{{Type: "image", URL: src}}
				}
			}
		}

		var bodyParts []string
		if summary != "" {
			bodyParts = append(bodyParts, summary)
		}
		if author != "" {
			bodyParts = append(bodyParts, "博客: "+author)
		}
		if len(topics) > 0 {
			bodyParts = append(bodyParts, "分类: "+strings.Join(topics, " / "))
		}
		content := strings.Join(bodyParts, "\n\n")
		if content == "" {
			content = title
		}

		fpKey := strings.TrimSpace(getAttr(row, "data-feed-id"))
		if fpKey == "" {
			fpKey = extURL
		}
		if fpKey == "" {
			fpKey = title
		}

		out = append(out, module.ScrapedItem{
			Title:       title,
			Summary:     TruncateRunes(summary, 220),
			Content:     content,
			ContentType: "markdown",
			RenderType:  "raw",
			SourceName:  "十年之约",
			Author:      author,
			ExternalURL: extURL,
			PublishedAt: pubTime,
			Fingerprint: StableFingerprint("foreverblog", fpKey),
			Media:       media,
		})
		if maxItems > 0 && len(out) >= maxItems {
			break
		}
	}
	return out, nil
}

func (f *ForeverBlogScraper) fetchAndParse(ctx context.Context, targetURL string, maxItems int) ([]module.ScrapedItem, error) {
	u := strings.TrimSpace(targetURL)
	if u == "" {
		return nil, fmt.Errorf("empty feed_url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultScraperUA)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/rss+xml,application/xml;q=0.9,*/*;q=0.8")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("unexpected http status %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	trimmed := bytes.TrimSpace(body)
	ct := strings.ToLower(resp.Header.Get("Content-Type"))
	if strings.Contains(ct, "xml") || bytes.HasPrefix(trimmed, []byte("<?xml")) || bytes.HasPrefix(trimmed, []byte("<rss")) || bytes.HasPrefix(trimmed, []byte("<feed")) {
		return ParseFeedBytes(trimmed, "foreverblog", "十年之约", maxItems)
	}
	return ParseForeverBlogHTML(trimmed, maxItems)
}

func (f *ForeverBlogScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	limit := cfg.GetInt("max_items", 20)
	if limit <= 0 {
		limit = 20
	}
	return f.fetchAndParse(ctx, f.resolveFeedURL(cfg), limit)
}

func (f *ForeverBlogScraper) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	items, err := f.fetchAndParse(ctx, f.resolveFeedURL(cfg), 3)
	if err != nil {
		return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: err.Error()}
	}
	return module.TestResult{
		Success:    true,
		MessageKey: "module.test.ok",
		Detail:     fmt.Sprintf("fetched %d foreverblog posts", len(items)),
	}
}
