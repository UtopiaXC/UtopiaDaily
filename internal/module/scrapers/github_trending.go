package scrapers

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/module"
)

type GitHubTrendingScraper struct {
	client *http.Client
}

func NewGitHubTrendingScraper() *GitHubTrendingScraper {
	return &GitHubTrendingScraper{
		client: &http.Client{Timeout: 20 * time.Second},
	}
}

func (g *GitHubTrendingScraper) Meta() module.Metadata {
	return module.Metadata{
		ID:      "github_trending",
		Kind:    module.KindScraper,
		Source:  module.SourceBuiltIn,
		Version: module.DefaultVersion,
		Author:  "UtopiaXC",
	}
}

func (g *GitHubTrendingScraper) ConfigSchema() []module.ConfigFieldSpec {
	return []module.ConfigFieldSpec{
		{Key: "languages", Type: "array", DefaultItems: []string{}, SortOrder: 1},
		{Key: "lookback_days", Type: "int", DefaultValue: "7", SortOrder: 2},
		{Key: "min_stars", Type: "int", DefaultValue: "50", SortOrder: 3},
		{Key: "max_items", Type: "int", DefaultValue: "20", SortOrder: 4},
		{Key: "github_token", Type: "password", Secret: true, DefaultValue: "", SortOrder: 5},
	}
}

func (g *GitHubTrendingScraper) Tasks() []module.TaskSpec {
	return []module.TaskSpec{
		{Key: "fetch_trending", DefaultCron: "0 9 * * *", DefaultEnabled: false},
	}
}

func (g *GitHubTrendingScraper) Locales() map[string]map[string]string {
	return map[string]map[string]string{
		"zh_CN": {
			"module.github_trending.name":                      "GitHub 开源项目推荐",
			"module.github_trending.description":               "基于 GitHub 官方 Search API 获取近期高星热门开源项目",
			"module.github_trending.config.languages.desc":     "编程语言筛选",
			"module.github_trending.config.languages.hint":     "留空表示全语言推荐，填写如 Go、Python、TypeScript 按语言过滤",
			"module.github_trending.config.lookback_days.desc": "回溯天数",
			"module.github_trending.config.lookback_days.hint": "仅检索最近该天数内创建的高热开源仓库",
			"module.github_trending.config.min_stars.desc":     "最低星标数",
			"module.github_trending.config.min_stars.hint":     "过滤 Star 数低于该阈值的仓库",
			"module.github_trending.config.max_items.desc":     "每次抓取条数",
			"module.github_trending.config.max_items.hint":     "每次返回的热门仓库上限",
			"module.github_trending.config.github_token.desc":  "GitHub Token",
			"module.github_trending.config.github_token.hint":  "可选个人访问令牌，用于提高 GitHub API 每小时请求限额",
			"module.github_trending.task.fetch_trending.name":  "抓取开源推荐",
			"module.github_trending.task.fetch_trending.desc":  "从 GitHub 官方接口拉取近期热门开源仓库",
		},
		"en_US": {
			"module.github_trending.name":                      "GitHub Open Source Radar",
			"module.github_trending.description":               "Discovers rising open source repositories via the official GitHub Search API",
			"module.github_trending.config.languages.desc":     "Languages",
			"module.github_trending.config.languages.hint":     "Leave empty for all languages, or add filters like Go, Python, Rust",
			"module.github_trending.config.lookback_days.desc": "Lookback Days",
			"module.github_trending.config.lookback_days.hint": "Search repositories created within this many days",
			"module.github_trending.config.min_stars.desc":     "Minimum Stars",
			"module.github_trending.config.min_stars.hint":     "Minimum GitHub star count required",
			"module.github_trending.config.max_items.desc":     "Max Items",
			"module.github_trending.config.max_items.hint":     "Maximum repositories collected per run",
			"module.github_trending.config.github_token.desc":  "GitHub Token",
			"module.github_trending.config.github_token.hint":  "Optional personal access token to increase API rate limits",
			"module.github_trending.task.fetch_trending.name":  "Fetch Trending Repos",
			"module.github_trending.task.fetch_trending.desc":  "Query GitHub Search API for popular new repositories",
		},
	}
}

type ghSearchResponse struct {
	Items []ghRepoItem `json:"items"`
}

type ghRepoItem struct {
	ID              int64    `json:"id"`
	FullName        string   `json:"full_name"`
	HTMLURL         string   `json:"html_url"`
	Description     string   `json:"description"`
	Language        string   `json:"language"`
	StargazersCount int      `json:"stargazers_count"`
	ForksCount      int      `json:"forks_count"`
	Topics          []string `json:"topics"`
	CreatedAt       string   `json:"created_at"`
	Owner           struct {
		Login string `json:"login"`
	} `json:"owner"`
}

func (g *GitHubTrendingScraper) searchRepos(ctx context.Context, lang string, lookbackDays, minStars, perPage int, token string) ([]ghRepoItem, error) {
	if lookbackDays <= 0 {
		lookbackDays = 7
	}
	if minStars < 0 {
		minStars = 0
	}
	if perPage <= 0 || perPage > 50 {
		perPage = 20
	}
	sinceDate := time.Now().AddDate(0, 0, -lookbackDays).Format("2006-01-02")
	qParts := []string{
		fmt.Sprintf("created:>=%s", sinceDate),
		fmt.Sprintf("stars:>=%d", minStars),
	}
	if trimmed := strings.TrimSpace(lang); trimmed != "" {
		qParts = append(qParts, fmt.Sprintf("language:%s", trimmed))
	}
	endpoint := "https://api.github.com/search/repositories?sort=stars&order=desc&per_page=" +
		fmt.Sprintf("%d&q=%s", perPage, url.QueryEscape(strings.Join(qParts, " ")))

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", defaultScraperUA)
	req.Header.Set("Accept", "application/vnd.github+json")
	if strings.TrimSpace(token) != "" {
		req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(token))
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		rawErr, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("github api status %d: %s", resp.StatusCode, strings.TrimSpace(string(rawErr)))
	}
	var payload ghSearchResponse
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}
	return payload.Items, nil
}

func (g *GitHubTrendingScraper) Scrape(ctx context.Context, _ string, cfg module.ConfigAccessor) ([]module.ScrapedItem, error) {
	langs := cfg.GetStringSlice("languages")
	lookback := cfg.GetInt("lookback_days", 7)
	minStars := cfg.GetInt("min_stars", 50)
	maxItems := cfg.GetInt("max_items", 20)
	token := cfg.GetString("github_token")

	if len(langs) == 0 {
		langs = []string{""}
	}

	seen := make(map[int64]bool)
	var out []module.ScrapedItem
	for _, lang := range langs {
		repos, err := g.searchRepos(ctx, lang, lookback, minStars, maxItems, token)
		if err != nil {
			return nil, err
		}
		for _, repo := range repos {
			if seen[repo.ID] {
				continue
			}
			seen[repo.ID] = true
			desc := strings.TrimSpace(repo.Description)
			if desc == "" {
				desc = repo.FullName
			}
			langLabel := repo.Language
			if langLabel == "" {
				langLabel = "General"
			}
			bodyLines := []string{
				desc,
				"",
				fmt.Sprintf("- **Stars**: %d", repo.StargazersCount),
				fmt.Sprintf("- **Forks**: %d", repo.ForksCount),
				fmt.Sprintf("- **Language**: %s", langLabel),
			}
			if len(repo.Topics) > 0 {
				bodyLines = append(bodyLines, fmt.Sprintf("- **Topics**: %s", strings.Join(repo.Topics, ", ")))
			}
			out = append(out, module.ScrapedItem{
				Title:       fmt.Sprintf("%s — %s", repo.FullName, TruncateRunes(desc, 60)),
				Summary:     fmt.Sprintf("[%s | %d Stars] %s", langLabel, repo.StargazersCount, TruncateRunes(desc, 160)),
				Content:     strings.Join(bodyLines, "\n"),
				ContentType: "markdown",
				RenderType:  "raw",
				SourceName:  "GitHub Trending",
				Author:      repo.Owner.Login,
				ExternalURL: repo.HTMLURL,
				PublishedAt: ParseFeedDate(repo.CreatedAt),
				Fingerprint: StableFingerprint("github_trending", fmt.Sprintf("%d", repo.ID)),
			})
			if maxItems > 0 && len(out) >= maxItems {
				return out, nil
			}
		}
	}
	return out, nil
}

func (g *GitHubTrendingScraper) TestConfig(ctx context.Context, cfg module.ConfigAccessor) module.TestResult {
	repos, err := g.searchRepos(ctx, "", cfg.GetInt("lookback_days", 7), cfg.GetInt("min_stars", 50), 3, cfg.GetString("github_token"))
	if err != nil {
		return module.TestResult{Success: false, MessageKey: "module.test.failed", Detail: err.Error()}
	}
	return module.TestResult{
		Success:    true,
		MessageKey: "module.test.ok",
		Detail:     fmt.Sprintf("fetched %d repositories", len(repos)),
	}
}
