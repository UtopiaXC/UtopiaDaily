package store

import (
	"context"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestOfficialStoreIndexAndOnlineInstall(t *testing.T) {
	if OfficialStoreIndexURL != "https://raw.githubusercontent.com/UtopiaXC/UtopiaDaily/main/store/store.json" {
		t.Fatalf("unexpected OfficialStoreIndexURL: %s", OfficialStoreIndexURL)
	}

	srv := httptest.NewServer(http.FileServer(http.Dir(filepath.Join("..", "..", "store"))))
	defer srv.Close()

	in := NewInstaller()
	idx, err := in.FetchIndex(context.Background(), srv.URL+"/store.json")
	if err != nil {
		t.Fatalf("FetchIndex online failed: %v", err)
	}
	if len(idx.Items) != 24 {
		t.Fatalf("expected 24 official store items, got %d", len(idx.Items))
	}

	var rssItem, modernTheme *StoreItem
	expectedMeta := map[string]struct {
		version string
		minCore string
	}{
		"bangumi_anime":               {version: "0.0.3", minCore: "0.2.2"},
		"bilibili_ranking_and_update": {version: "0.0.3", minCore: "0.2.2"},
		"telegram_channel":            {version: "0.0.2", minCore: "0.2.4"},
		"bark_pusher":                 {version: "0.0.2", minCore: "0.2.5"},
		"dingtalk_pusher":             {version: "0.0.2", minCore: "0.2.5"},
		"discord_pusher":              {version: "0.0.2", minCore: "0.2.5"},
		"feishu_pusher":               {version: "0.0.2", minCore: "0.2.5"},
		"gotify_pusher":               {version: "0.0.2", minCore: "0.2.5"},
		"qq_onebot_pusher":            {version: "0.0.2", minCore: "0.2.5"},
		"telegram_pusher":             {version: "0.0.2", minCore: "0.2.5"},
		"webhook_pusher":              {version: "0.0.2", minCore: "0.2.5"},
		"wecom_pusher":                {version: "0.0.2", minCore: "0.2.5"},
		"feed":                        {version: "0.0.4", minCore: "0.2.3"},
		"modern":                      {version: "0.0.4", minCore: "0.2.3"},
		"push_modern":                 {version: "0.0.2", minCore: "0.2.3"},
	}
	for i := range idx.Items {
		it := &idx.Items[i]
		expectedVer := "0.0.1"
		if meta, ok := expectedMeta[it.ID]; ok {
			expectedVer = meta.version
			if it.MinCoreVersion != meta.minCore {
				t.Fatalf("expected item %s min_core_version %s, got %s", it.ID, meta.minCore, it.MinCoreVersion)
			}
		}
		if it.Version != expectedVer {
			t.Fatalf("expected item %s version %s, got %s", it.ID, expectedVer, it.Version)
		}
		expectedArchive := OfficialStoreRawBase + "packages/" + it.ID + "-" + expectedVer + ".zip"
		if it.DownloadURL != expectedArchive {
			t.Fatalf("expected item %s download URL %s, got %s", it.ID, expectedArchive, it.DownloadURL)
		}
		if it.ID == "rss_feed" {
			rssItem = it
		}
		if it.ID == "modern" {
			modernTheme = it
		}
	}
	if rssItem == nil || modernTheme == nil {
		t.Fatalf("expected rss_feed and modern items in official store")
	}

	tmpDir := t.TempDir()
	rssURL := srv.URL + "/" + strings.TrimPrefix(rssItem.DownloadURL, OfficialStoreRawBase)
	sha, err := in.DownloadAndInstall(
		context.Background(),
		rssURL,
		rssItem.SHA256,
		rssItem.ID,
		rssItem.Kind,
		filepath.Join(tmpDir, "plugins", "scrapers", rssItem.ID),
	)
	if err != nil || sha != rssItem.SHA256 {
		t.Fatalf("install rss_feed online failed: sha=%q want=%q err=%v", sha, rssItem.SHA256, err)
	}

	modernURL := srv.URL + "/" + strings.TrimPrefix(modernTheme.DownloadURL, OfficialStoreRawBase)
	tSha, err := in.DownloadAndInstall(
		context.Background(),
		modernURL,
		modernTheme.SHA256,
		modernTheme.ID,
		modernTheme.Kind,
		filepath.Join(tmpDir, "themes", "newspaper", modernTheme.ID),
	)
	if err != nil || tSha != modernTheme.SHA256 {
		t.Fatalf("install modern theme online failed: sha=%q want=%q err=%v", tSha, modernTheme.SHA256, err)
	}
}
