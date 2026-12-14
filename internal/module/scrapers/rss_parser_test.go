package scrapers

import (
	"testing"
)

func TestParseFeedBytesRSSAndAtom(t *testing.T) {
	rssXML := `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0">
  <channel>
    <title>十年之约</title>
    <item>
      <title>独立博客的十年故事</title>
      <link>https://example.com/post/1</link>
      <guid>post-1</guid>
      <description><![CDATA[<p>这是一段包含 <strong>HTML</strong> 的正文。</p>]]></description>
      <pubDate>Mon, 14 Dec 2026 08:00:00 +0800</pubDate>
      <author>Alice</author>
    </item>
  </channel>
</rss>`

	rssItems, err := ParseFeedBytes([]byte(rssXML), "foreverblog", "十年之约", 10)
	if err != nil {
		t.Fatalf("rss parse failed: %v", err)
	}
	if len(rssItems) != 1 {
		t.Fatalf("expected 1 rss item, got %d", len(rssItems))
	}
	if rssItems[0].Title != "独立博客的十年故事" || rssItems[0].SourceName != "十年之约" {
		t.Fatalf("unexpected rss item: %+v", rssItems[0])
	}

	atomXML := `<?xml version="1.0" encoding="UTF-8"?>
<feed xmlns="http://www.w3.org/2005/Atom">
  <title>阮一峰的网络日志</title>
  <entry>
    <id>urn:uuid:weekly-400</id>
    <title>科技爱好者周刊第 400 期</title>
    <link rel="alternate" href="https://www.ruanyifeng.com/blog/2026/12/weekly-400.html"/>
    <published>2026-12-14T08:00:00Z</published>
    <author><name>阮一峰</name></author>
    <summary type="html">开源与工程实践精选</summary>
  </entry>
</feed>`

	atomItems, err := ParseFeedBytes([]byte(atomXML), "ruanyifeng_weekly", "阮一峰的网络日志", 10)
	if err != nil {
		t.Fatalf("atom parse failed: %v", err)
	}
	if len(atomItems) != 1 {
		t.Fatalf("expected 1 atom item, got %d", len(atomItems))
	}
	if atomItems[0].Author != "阮一峰" || atomItems[0].ExternalURL == "" {
		t.Fatalf("unexpected atom item: %+v", atomItems[0])
	}
}

func TestParseForeverBlogHTML(t *testing.T) {
	sampleHTML := `<!doctype html>
<html><body>
<div class="feeds-list">
  <article class="feed-row" id="feed-170451" data-feed-id="170451" data-category="读书">
    <time>2026-12-14</time>
    <a class="feed-row__shot" href="http://xwsir.cn/memo/662"><img src="https://www.foreverblog.cn/storage/screenshots/feeds/170451/thumb.webp" alt=""></a>
    <div class="feed-row__article">
      <a href="http://xwsir.cn/memo/662" target="_blank">今天穿保暖内衣了<fb-ic name="ext" size="13"></fb-ic></a>
      <p>当气温来到 3 度的时候，我再也坚持不住了。</p>
      <div class="feed-row__meta">
        <div class="feed-row__blog">
          <a href="https://www.foreverblog.cn/blog/1105.html">小王先森</a>
          <span>在约满 6 年</span>
        </div>
        <span class="feed-row__topics"><span class="topic-label">读书</span></span>
      </div>
    </div>
  </article>
</div>
</body></html>`

	items, err := ParseForeverBlogHTML([]byte(sampleHTML), 10)
	if err != nil {
		t.Fatalf("foreverblog html parse failed: %v", err)
	}
	if len(items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(items))
	}
	it := items[0]
	if it.Title != "今天穿保暖内衣了" || it.Author != "小王先森" || it.ExternalURL != "http://xwsir.cn/memo/662" {
		t.Fatalf("unexpected item fields: %+v", it)
	}
	if len(it.Media) != 1 || it.Media[0].URL == "" {
		t.Fatalf("expected screenshot attachment, got %+v", it.Media)
	}
}
