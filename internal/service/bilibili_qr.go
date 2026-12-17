package service

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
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

type BilibiliUploaderInfo struct {
	UID  string `json:"uid"`
	Name string `json:"name"`
}

var biliMixinTab = []int{
	46, 47, 18, 2, 53, 8, 23, 32, 15, 50, 10, 31, 58, 3, 45, 35, 27, 43, 5, 49,
	33, 9, 42, 19, 29, 28, 14, 39, 12, 38, 41, 13, 37, 48, 7, 16, 24, 55, 40,
	61, 26, 17, 0, 1, 60, 51, 30, 4, 22, 25, 54, 21, 56, 59, 6, 63, 57, 62, 11,
	36, 20, 34, 44, 52,
}

func biliDoJSON(ctx context.Context, client *http.Client, endpoint, referer, rawCookie string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", biliQRDesktopUA)
	if referer != "" {
		req.Header.Set("Referer", referer)
	} else {
		req.Header.Set("Referer", "https://www.bilibili.com/")
	}
	req.Header.Set("Origin", "https://www.bilibili.com")
	req.Header.Set("Accept", "application/json, text/plain, */*")
	if strings.TrimSpace(rawCookie) != "" {
		req.Header.Set("Cookie", strings.TrimSpace(rawCookie))
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return err
	}
	return json.Unmarshal(raw, out)
}

func stripWbiChars(val string) string {
	var b strings.Builder
	b.Grow(len(val))
	for _, r := range val {
		if strings.ContainsRune("!'()*", r) {
			continue
		}
		b.WriteRune(r)
	}
	return b.String()
}

func wbiSignParams(params map[string]string, imgURL, subURL string) (string, error) {
	extractKey := func(u string) string {
		u = strings.TrimSpace(u)
		if idx := strings.LastIndex(u, "/"); idx >= 0 {
			u = u[idx+1:]
		}
		if dot := strings.Index(u, "."); dot >= 0 {
			u = u[:dot]
		}
		return u
	}
	rawKey := extractKey(imgURL) + extractKey(subURL)
	if rawKey == "" {
		return "", errors.New("missing wbi keys")
	}
	var mixin strings.Builder
	for _, idx := range biliMixinTab {
		if idx >= 0 && idx < len(rawKey) && mixin.Len() < 32 {
			mixin.WriteByte(rawKey[idx])
		}
	}
	copied := make(map[string]string, len(params)+1)
	for k, v := range params {
		copied[k] = stripWbiChars(v)
	}
	copied["wts"] = strconv.FormatInt(time.Now().Unix(), 10)
	keys := make([]string, 0, len(copied))
	for k := range copied {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	q := url.Values{}
	for _, k := range keys {
		q.Set(k, copied[k])
	}
	encoded := q.Encode()
	sum := md5.Sum([]byte(encoded + mixin.String()))
	return encoded + "&w_rid=" + hex.EncodeToString(sum[:]), nil
}

func lookupBilibiliUploader(ctx context.Context, rawCookie, uid string) (*BilibiliUploaderInfo, error) {
	uid = strings.TrimSpace(uid)
	if i := strings.Index(uid, "|"); i >= 0 {
		uid = strings.TrimSpace(uid[:i])
	}
	parsedUID, err := strconv.ParseInt(uid, 10, 64)
	if err != nil || parsedUID <= 0 {
		return nil, errors.New("invalid numeric bilibili UID")
	}
	uid = strconv.FormatInt(parsedUID, 10)

	client := netutil.NewHTTPClientWithContext(ctx, 15*time.Second)
	var cardResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			Card struct {
				Mid  string `json:"mid"`
				Name string `json:"name"`
			} `json:"card"`
		} `json:"data"`
	}
	cardURL := "https://api.bilibili.com/x/web-interface/card?mid=" + url.QueryEscape(uid)
	if err := biliDoJSON(ctx, client, cardURL, "https://space.bilibili.com/"+uid, rawCookie, &cardResp); err == nil {
		if cardResp.Code == 0 && strings.TrimSpace(cardResp.Data.Card.Name) != "" {
			return &BilibiliUploaderInfo{
				UID:  uid,
				Name: strings.TrimSpace(cardResp.Data.Card.Name),
			}, nil
		}
	}

	var navResp struct {
		Code int `json:"code"`
		Data struct {
			WbiImg struct {
				ImgURL string `json:"img_url"`
				SubURL string `json:"sub_url"`
			} `json:"wbi_img"`
		} `json:"data"`
	}
	if err := biliDoJSON(ctx, client, "https://api.bilibili.com/x/web-interface/nav", "https://www.bilibili.com/", rawCookie, &navResp); err == nil {
		if qs, wErr := wbiSignParams(map[string]string{"mid": uid}, navResp.Data.WbiImg.ImgURL, navResp.Data.WbiImg.SubURL); wErr == nil {
			var accResp struct {
				Code    int    `json:"code"`
				Message string `json:"message"`
				Data    struct {
					Mid  int64  `json:"mid"`
					Name string `json:"name"`
				} `json:"data"`
			}
			accURL := "https://api.bilibili.com/x/space/wbi/acc/info?" + qs
			if aErr := biliDoJSON(ctx, client, accURL, "https://space.bilibili.com/"+uid, rawCookie, &accResp); aErr == nil && accResp.Code == 0 && strings.TrimSpace(accResp.Data.Name) != "" {
				return &BilibiliUploaderInfo{
					UID:  uid,
					Name: strings.TrimSpace(accResp.Data.Name),
				}, nil
			}
		}
	}

	if cardResp.Message != "" {
		return nil, fmt.Errorf("bilibili uploader lookup failed (%d): %s", cardResp.Code, cardResp.Message)
	}
	return nil, errors.New("bilibili uploader not found")
}

func fetchBilibiliFollowings(ctx context.Context, rawCookie string) ([]BilibiliUploaderInfo, error) {
	rawCookie = strings.TrimSpace(rawCookie)
	if rawCookie == "" {
		return nil, errors.New("bilibili login cookie is required")
	}
	client := netutil.NewHTTPClientWithContext(ctx, 20*time.Second)

	var navResp struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			IsLogin bool  `json:"isLogin"`
			Mid     int64 `json:"mid"`
		} `json:"data"`
	}
	if err := biliDoJSON(ctx, client, "https://api.bilibili.com/x/web-interface/nav", "https://www.bilibili.com/", rawCookie, &navResp); err != nil {
		return nil, err
	}
	if navResp.Code != 0 || !navResp.Data.IsLogin || navResp.Data.Mid <= 0 {
		return nil, fmt.Errorf("bilibili not logged in (%d): %s", navResp.Code, navResp.Message)
	}

	selfUID := strconv.FormatInt(navResp.Data.Mid, 10)
	referer := "https://space.bilibili.com/" + selfUID + "/fans/follow"
	out := make([]BilibiliUploaderInfo, 0, 100)
	seen := make(map[string]struct{})
	const pageSize = 50
	for pn := 1; pn <= 40; pn++ {
		endpoint := fmt.Sprintf("https://api.bilibili.com/x/relation/followings?vmid=%s&pn=%d&ps=%d&order=desc", selfUID, pn, pageSize)
		var relResp struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
			Data    struct {
				Total int `json:"total"`
				List  []struct {
					Mid   int64  `json:"mid"`
					UName string `json:"uname"`
				} `json:"list"`
			} `json:"data"`
		}
		if err := biliDoJSON(ctx, client, endpoint, referer, rawCookie, &relResp); err != nil {
			return nil, err
		}
		if relResp.Code != 0 {
			return nil, fmt.Errorf("bilibili followings error (%d): %s", relResp.Code, relResp.Message)
		}
		if len(relResp.Data.List) == 0 {
			break
		}
		for _, item := range relResp.Data.List {
			if item.Mid <= 0 {
				continue
			}
			uid := strconv.FormatInt(item.Mid, 10)
			if _, ok := seen[uid]; ok {
				continue
			}
			seen[uid] = struct{}{}
			out = append(out, BilibiliUploaderInfo{
				UID:  uid,
				Name: strings.TrimSpace(item.UName),
			})
		}
		if len(relResp.Data.List) < pageSize || (relResp.Data.Total > 0 && len(out) >= relResp.Data.Total) {
			break
		}
	}
	return out, nil
}
