package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/common"
	"github.com/UtopiaXC/UtopiaDaily/internal/config"
	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
)

const githubReleasesAPIURL = "https://api.github.com/repos/UtopiaXC/UtopiaDaily/releases?per_page=20"

type UpdateCheckResult struct {
	CurrentVersion string     `json:"current_version"`
	LatestVersion  string     `json:"latest_version"`
	HasUpdate      bool       `json:"has_update"`
	IsPrerelease   bool       `json:"is_prerelease"`
	ReleaseName    string     `json:"release_name"`
	ReleaseURL     string     `json:"release_url"`
	PublishedAt    *time.Time `json:"published_at,omitempty"`
	CheckedAt      time.Time  `json:"checked_at"`
}

type githubReleaseEntry struct {
	TagName     string     `json:"tag_name"`
	Name        string     `json:"name"`
	HTMLURL     string     `json:"html_url"`
	Draft       bool       `json:"draft"`
	Prerelease  bool       `json:"prerelease"`
	PublishedAt *time.Time `json:"published_at"`
}

func (s *ConfigService) CheckSystemUpdate(ctx context.Context, includePrerelease bool) (*UpdateCheckResult, error) {
	if s.proxySvc != nil {
		ctx = s.proxySvc.ResolveContextForGlobal(ctx)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, githubReleasesAPIURL, nil)
	if err != nil {
		return nil, common.NewAPIError(http.StatusInternalServerError, common.ErrOperationFailed)
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", fmt.Sprintf("UtopiaDaily/%s", config.Version))

	client := netutil.NewHTTPClientWithContext(ctx, 10*time.Second)
	resp, err := client.Do(req)
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed, map[string]any{"detail": err.Error()})
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed, map[string]any{
			"status_code": resp.StatusCode,
		})
	}
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed)
	}

	var releases []githubReleaseEntry
	if err := json.Unmarshal(raw, &releases); err != nil {
		return nil, common.NewAPIError(http.StatusBadGateway, common.ErrOperationFailed)
	}

	var best *githubReleaseEntry
	for i := range releases {
		rel := &releases[i]
		if rel.Draft || strings.TrimSpace(rel.TagName) == "" {
			continue
		}
		if rel.Prerelease && !includePrerelease {
			continue
		}
		if best == nil || compareSemver(rel.TagName, best.TagName) > 0 {
			best = rel
		}
	}

	now := time.Now().UTC()
	curVer := strings.TrimPrefix(strings.TrimSpace(config.Version), "v")
	if best == nil {
		return &UpdateCheckResult{
			CurrentVersion: curVer,
			LatestVersion:  curVer,
			HasUpdate:      false,
			CheckedAt:      now,
		}, nil
	}

	latestVer := strings.TrimPrefix(strings.TrimSpace(best.TagName), "v")
	relName := strings.TrimSpace(best.Name)
	if relName == "" {
		relName = best.TagName
	}
	return &UpdateCheckResult{
		CurrentVersion: curVer,
		LatestVersion:  latestVer,
		HasUpdate:      compareSemver(latestVer, curVer) > 0,
		IsPrerelease:   best.Prerelease,
		ReleaseName:    relName,
		ReleaseURL:     best.HTMLURL,
		PublishedAt:    best.PublishedAt,
		CheckedAt:      now,
	}, nil
}

type parsedSemver struct {
	major int
	minor int
	patch int
	pre   string
}

func parseSemver(v string) parsedSemver {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(strings.TrimPrefix(v, "v"), "V")
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	var pre string
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		pre = v[idx+1:]
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	var out parsedSemver
	if len(parts) > 0 {
		out.major, _ = strconv.Atoi(parts[0])
	}
	if len(parts) > 1 {
		out.minor, _ = strconv.Atoi(parts[1])
	}
	if len(parts) > 2 {
		out.patch, _ = strconv.Atoi(parts[2])
	}
	out.pre = pre
	return out
}

func compareSemver(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	if pa.major != pb.major {
		if pa.major > pb.major {
			return 1
		}
		return -1
	}
	if pa.minor != pb.minor {
		if pa.minor > pb.minor {
			return 1
		}
		return -1
	}
	if pa.patch != pb.patch {
		if pa.patch > pb.patch {
			return 1
		}
		return -1
	}
	if pa.pre == pb.pre {
		return 0
	}
	// Release without pre-release tag is newer than one with pre-release tag
	if pa.pre == "" {
		return 1
	}
	if pb.pre == "" {
		return -1
	}
	if pa.pre > pb.pre {
		return 1
	}
	return -1
}
