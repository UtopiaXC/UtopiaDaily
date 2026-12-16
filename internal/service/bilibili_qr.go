package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/UtopiaXC/UtopiaDaily/internal/pkg/netutil"
)

const biliQRDesktopUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0.0.0 Safari/537.36"

type BilibiliQRSession struct {
	URL       string `json:"url"`
	QRCodeKey string `json:"qrcode_key"`
}

type BilibiliQRPollResult struct {
	Status  string `json:"status"` // waiting | scanned | confirmed | expired
	Code    int    `json:"code"`
	Message string `json:"message"`
	Cookie  string `json:"cookie,omitempty"`
}

func generateBilibiliQR(ctx context.Context) (*BilibiliQRSession, error) {
	client := netutil.NewHTTPClientWithContext(ctx, 15*time.Second)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://passport.bilibili.com/x/passport-login/web/qrcode/generate", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", biliQRDesktopUA)
	req.Header.Set("Referer", "https://passport.bilibili.com/login")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			URL       string `json:"url"`
			QRCodeKey string `json:"qrcode_key"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}
	if parsed.Code != 0 || parsed.Data.URL == "" || parsed.Data.QRCodeKey == "" {
		return nil, fmt.Errorf("qrcode generate failed (%d): %s", parsed.Code, parsed.Message)
	}
	return &BilibiliQRSession{
		URL:       parsed.Data.URL,
		QRCodeKey: parsed.Data.QRCodeKey,
	}, nil
}

func pollBilibiliQR(ctx context.Context, qrcodeKey string) (*BilibiliQRPollResult, error) {
	qrcodeKey = strings.TrimSpace(qrcodeKey)
	if qrcodeKey == "" {
		return nil, errors.New("qrcode_key is required")
	}

	client := netutil.NewHTTPClientWithContext(ctx, 15*time.Second)
	endpoint := "https://passport.bilibili.com/x/passport-login/web/qrcode/poll?qrcode_key=" + url.QueryEscape(qrcodeKey)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", biliQRDesktopUA)
	req.Header.Set("Referer", "https://passport.bilibili.com/login")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	var parsed struct {
		Code int `json:"code"`
		Data struct {
			URL          string `json:"url"`
			RefreshToken string `json:"refresh_token"`
			Timestamp    int64  `json:"timestamp"`
			Code         int    `json:"code"`
			Message      string `json:"message"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return nil, err
	}

	res := &BilibiliQRPollResult{
		Code:    parsed.Data.Code,
		Message: parsed.Data.Message,
	}
	switch parsed.Data.Code {
	case 0:
		res.Status = "confirmed"
		cookieMap := make(map[string]string)
		for _, ck := range resp.Cookies() {
			if ck.Name != "" && ck.Value != "" {
				cookieMap[ck.Name] = ck.Value
			}
		}
		if parsed.Data.URL != "" {
			if u, err := url.Parse(parsed.Data.URL); err == nil {
				for _, key := range []string{"DedeUserID", "DedeUserID__ckMd5", "SESSDATA", "bili_jct", "sid"} {
					if v := u.Query().Get(key); v != "" {
						cookieMap[key] = v
					}
				}
			}
		}
		if len(cookieMap) == 0 {
			return nil, errors.New("login confirmed without cookies")
		}
		keys := make([]string, 0, len(cookieMap))
		for k := range cookieMap {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		parts := make([]string, 0, len(keys))
		for _, k := range keys {
			parts = append(parts, fmt.Sprintf("%s=%s", k, cookieMap[k]))
		}
		res.Cookie = strings.Join(parts, "; ")
	case 86101:
		res.Status = "waiting"
	case 86090:
		res.Status = "scanned"
	case 86038:
		res.Status = "expired"
	default:
		res.Status = "waiting"
	}
	return res, nil
}
