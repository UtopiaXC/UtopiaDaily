package scrapers

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/xml"
	"fmt"
	"html"
	"io"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
	xhtml "golang.org/x/net/html"
)

const defaultScraperUA = "UtopiaDaily/0.2.0 (+https://github.com/UtopiaXC/UtopiaDaily)"

var multiSpaceRe = regexp.MustCompile(`\s+`)

type rssRoot struct {
	Channel rssChannel `xml:"channel"`
	Items   []rssItem  `xml:"item"`
}

type rssChannel struct {
	Title string    `xml:"title"`
	Items []rssItem `xml:"item"`
}

type rssItem struct {
	Title          string       `xml:"title"`
	Link           string       `xml:"link"`
	GUID           string       `xml:"guid"`
	Description    string       `xml:"description"`
	ContentEncoded string       `xml:"encoded"`
	Author         string       `xml:"author"`
	Creator        string       `xml:"creator"`
	PubDate        string       `xml:"pubDate"`
	DCDate         string       `xml:"date"`
	Enclosure      rssEnclosure `xml:"enclosure"`
}

type rssEnclosure struct {
	URL  string `xml:"url,attr"`
	Type string `xml:"type,attr"`
}

type atomFeed struct {
	Title   string      `xml:"title"`
	Entries []atomEntry `xml:"entry"`
}

type atomEntry struct {
	ID        string     `xml:"id"`
	Title     string     `xml:"title"`
	Links     []atomLink `xml:"link"`
	Summary   atomText   `xml:"summary"`
	Content   atomText   `xml:"content"`
	Author    atomAuthor `xml:"author"`
	Published string     `xml:"published"`
	Updated   string     `xml:"updated"`
}

type atomLink struct {
	Href string `xml:"href,attr"`
	Rel  string `xml:"rel,attr"`
	Type string `xml:"type,attr"`
}

type atomText struct {
	Type string `xml:"type,attr"`
	Body string `xml:",chardata"`
}

type atomAuthor struct {
	Name string `xml:"name"`
}

func StableFingerprint(prefix, key string) string {
	sum := sha256.Sum256([]byte(prefix + "|" + strings.TrimSpace(key)))
	return prefix + ":" + hex.EncodeToString(sum[:16])
}

func StripHTMLText(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	doc, err := xhtml.Parse(strings.NewReader(trimmed))
	if err != nil {
		return strings.TrimSpace(multiSpaceRe.ReplaceAllString(html.UnescapeString(trimmed), " "))
	}
	var b strings.Builder
	var walk func(*xhtml.Node)
	walk = func(n *xhtml.Node) {
		if n.Type == xhtml.ElementNode && (n.Data == "script" || n.Data == "style") {
			return
		}
		if n.Type == xhtml.TextNode {
			b.WriteString(n.Data)
			b.WriteByte(' ')
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(html.UnescapeString(b.String()), " "))
}

func TruncateRunes(s string, max int) string {
	if max <= 0 {
		return s
	}
	r := []rune(strings.TrimSpace(s))
	if len(r) <= max {
		return string(r)
	}
	return strings.TrimSpace(string(r[:max])) + "..."
}

func ParseFeedDate(raw string) time.Time {
	s := strings.TrimSpace(raw)
	if s == "" {
		return time.Now()
	}
	layouts := []string{
		time.RFC3339,
		time.RFC3339Nano,
		time.RFC1123Z,
		time.RFC1123,
		time.RFC822Z,
		time.RFC822,
		"2006-01-02 15:04:05 -0700",
		"2006-01-02 15:04:05",
		"2006-01-02T15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t
		}
	}
	return time.Now()
}

func ParseFeedBytes(data []byte, fingerprintPrefix, fallbackSource string, maxItems int) ([]module.ScrapedItem, error) {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("empty feed payload")
	}

	var root probeRoot
	dec := xml.NewDecoder(bytes.NewReader(trimmed))
	dec.CharsetReader = passThroughCharsetReader
	if err := dec.Decode(&root); err != nil {
		return nil, fmt.Errorf("decode xml root: %w", err)
	}

	switch strings.ToLower(root.XMLName.Local) {
	case "feed":
		return parseAtomBytes(trimmed, fingerprintPrefix, fallbackSource, maxItems)
	case "rss", "rdf":
		return parseRSSBytes(trimmed, fingerprintPrefix, fallbackSource, maxItems)
	default:
		if items, err := parseRSSBytes(trimmed, fingerprintPrefix, fallbackSource, maxItems); err == nil && len(items) > 0 {
			return items, nil
		}
		return parseAtomBytes(trimmed, fingerprintPrefix, fallbackSource, maxItems)
	}
}

type probeRoot struct {
	XMLName xml.Name
}

func passThroughCharsetReader(_ string, input io.Reader) (io.Reader, error) {
	return input, nil
}

func parseRSSBytes(data []byte, prefix, fallbackSource string, maxItems int) ([]module.ScrapedItem, error) {
	var feed rssRoot
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.CharsetReader = passThroughCharsetReader
	if err := dec.Decode(&feed); err != nil {
		return nil, fmt.Errorf("decode rss: %w", err)
	}
	items := feed.Channel.Items
	if len(items) == 0 {
		items = feed.Items
	}
	srcName := strings.TrimSpace(fallbackSource)
	if srcName == "" {
		srcName = strings.TrimSpace(StripHTMLText(feed.Channel.Title))
	}
	if srcName == "" {
		srcName = "RSS"
	}

	out := make([]module.ScrapedItem, 0, len(items))
	for _, it := range items {
		title := strings.TrimSpace(StripHTMLText(it.Title))
		link := strings.TrimSpace(it.Link)
		if title == "" && link == "" {
			continue
		}
		if title == "" {
			title = link
		}
		rawBody := strings.TrimSpace(it.ContentEncoded)
		if rawBody == "" {
			rawBody = strings.TrimSpace(it.Description)
		}
		plainBody := StripHTMLText(rawBody)
		summary := TruncateRunes(plainBody, 220)
		contentType := "html"
		content := rawBody
		if !strings.Contains(rawBody, "<") {
			contentType = "markdown"
			content = plainBody
		}
		author := strings.TrimSpace(it.Creator)
		if author == "" {
			author = strings.TrimSpace(it.Author)
		}
		pubStr := strings.TrimSpace(it.PubDate)
		if pubStr == "" {
			pubStr = strings.TrimSpace(it.DCDate)
		}
		fpKey := strings.TrimSpace(it.GUID)
		if fpKey == "" {
			fpKey = link
		}
		if fpKey == "" {
			fpKey = title
		}

		item := module.ScrapedItem{
			Title:       title,
			Summary:     summary,
			Content:     content,
			ContentType: contentType,
			RenderType:  "raw",
			SourceName:  srcName,
			Author:      author,
			ExternalURL: link,
			PublishedAt: ParseFeedDate(pubStr),
			Fingerprint: StableFingerprint(prefix, fpKey),
		}
		if strings.HasPrefix(strings.ToLower(strings.TrimSpace(it.Enclosure.Type)), "image/") && strings.TrimSpace(it.Enclosure.URL) != "" {
			item.Media = []module.ScrapedMedia{{Type: "image", URL: strings.TrimSpace(it.Enclosure.URL)}}
		}
		out = append(out, item)
		if maxItems > 0 && len(out) >= maxItems {
			break
		}
	}
	return out, nil
}

func parseAtomBytes(data []byte, prefix, fallbackSource string, maxItems int) ([]module.ScrapedItem, error) {
	var feed atomFeed
	dec := xml.NewDecoder(bytes.NewReader(data))
	dec.CharsetReader = passThroughCharsetReader
	if err := dec.Decode(&feed); err != nil {
		return nil, fmt.Errorf("decode atom: %w", err)
	}
	srcName := strings.TrimSpace(fallbackSource)
	if srcName == "" {
		srcName = strings.TrimSpace(StripHTMLText(feed.Title))
	}
	if srcName == "" {
		srcName = "Atom"
	}

	out := make([]module.ScrapedItem, 0, len(feed.Entries))
	for _, entry := range feed.Entries {
		title := strings.TrimSpace(StripHTMLText(entry.Title))
		link := ""
		for _, l := range entry.Links {
			if l.Rel == "" || l.Rel == "alternate" {
				link = strings.TrimSpace(l.Href)
				break
			}
		}
		if link == "" && len(entry.Links) > 0 {
			link = strings.TrimSpace(entry.Links[0].Href)
		}
		if title == "" && link == "" {
			continue
		}
		if title == "" {
			title = link
		}
		rawBody := strings.TrimSpace(entry.Content.Body)
		if rawBody == "" {
			rawBody = strings.TrimSpace(entry.Summary.Body)
		}
		plainBody := StripHTMLText(rawBody)
		sumPlain := StripHTMLText(entry.Summary.Body)
		if sumPlain == "" {
			sumPlain = plainBody
		}
		summary := TruncateRunes(sumPlain, 220)
		contentType := "html"
		content := rawBody
		if !strings.Contains(rawBody, "<") {
			contentType = "markdown"
			content = plainBody
		}
		pubStr := strings.TrimSpace(entry.Published)
		if pubStr == "" {
			pubStr = strings.TrimSpace(entry.Updated)
		}
		fpKey := strings.TrimSpace(entry.ID)
		if fpKey == "" {
			fpKey = link
		}
		if fpKey == "" {
			fpKey = title
		}

		out = append(out, module.ScrapedItem{
			Title:       title,
			Summary:     summary,
			Content:     content,
			ContentType: contentType,
			RenderType:  "raw",
			SourceName:  srcName,
			Author:      strings.TrimSpace(entry.Author.Name),
			ExternalURL: link,
			PublishedAt: ParseFeedDate(pubStr),
			Fingerprint: StableFingerprint(prefix, fpKey),
		})
		if maxItems > 0 && len(out) >= maxItems {
			break
		}
	}
	return out, nil
}

func FetchFeed(
	ctx context.Context,
	client *http.Client,
	feedURL, userAgent, fingerprintPrefix, fallbackSource string,
	maxItems int,
) ([]module.ScrapedItem, error) {
	u := strings.TrimSpace(feedURL)
	if u == "" {
		return nil, fmt.Errorf("empty feed url")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	ua := strings.TrimSpace(userAgent)
	if ua == "" {
		ua = defaultScraperUA
	}
	req.Header.Set("User-Agent", ua)
	req.Header.Set("Accept", "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.8")

	resp, err := client.Do(req)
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
	return ParseFeedBytes(body, fingerprintPrefix, fallbackSource, maxItems)
}

func TestFeedEndpoint(ctx context.Context, client *http.Client, feedURL, userAgent, prefix, fallbackSource string) module.TestResult {
	items, err := FetchFeed(ctx, client, feedURL, userAgent, prefix, fallbackSource, 3)
	if err != nil {
		return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: err.Error()}
	}
	return module.TestResult{
		Success:    true,
		MessageKey: "module.test.ok",
		Detail:     fmt.Sprintf("fetched %d feed items", len(items)),
	}
}
