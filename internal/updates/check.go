// Package updates checks GitHub releases and installs signed MyGo archives.
package updates

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"

	"yohaku"
)

const Releases = "https://github.com/topit/yohaku/releases"
const api = "https://api.github.com/repos/topit/yohaku/releases"

type Release struct {
	Tag     string                  `json:"tag_name"`
	Draft   bool                    `json:"draft"`
	Preview bool                    `json:"prerelease"`
	Assets  []struct{ Name string } `json:"assets"`
}

func version(s string) []int {
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return nil
	}
	var v [3]int
	for i, part := range parts {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 || strconv.Itoa(n) != part {
			return nil
		}
		v[i] = n
	}
	return v[:]
}

// Cache the first page in memory between manual checks. The UI permits one
// request at a time. Later pages can shift when a new release is published.
type Checker struct {
	etag  string
	first []Release
	retry time.Time
}

var ErrLimited = errors.New("release check rate limited")

func (c *Checker) Check() (Release, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return c.check(ctx, api, yohaku.Version, yohaku.Preview)
}

func (c *Checker) check(ctx context.Context, endpoint, current string, preview bool) (Release, error) {
	if time.Now().Before(c.retry) {
		return Release{}, ErrLimited
	}
	best := version(current)
	var latest Release
	for page := 1; ; page++ {
		items, err := c.page(ctx, endpoint, page)
		if err != nil {
			return Release{}, err
		}
		for _, r := range items {
			if r.Draft || (r.Preview && !preview) || !strings.HasPrefix(r.Tag, "v") {
				continue
			}
			if v := version(r.Tag[1:]); slices.Compare(v, best) > 0 {
				best, latest = v, r
			}
		}
		if len(items) < 100 {
			return latest, nil
		}
	}
}

func (c *Checker) page(ctx context.Context, endpoint string, page int) ([]Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s?per_page=100&page=%d", endpoint, page), nil)
	if err != nil {
		return nil, err
	}
	if page == 1 && c.etag != "" {
		req.Header.Set("If-None-Match", c.etag)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusNotModified:
		if page == 1 && c.first != nil {
			return c.first, nil
		}
	case http.StatusForbidden, http.StatusTooManyRequests:
		c.retry = time.Now().Add(time.Minute)
		if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil {
			c.retry = time.Now().Add(time.Duration(seconds) * time.Second)
		}
		if resp.Header.Get("X-RateLimit-Remaining") == "0" {
			reset, _ := strconv.ParseInt(resp.Header.Get("X-RateLimit-Reset"), 10, 64)
			if t := time.Unix(reset, 0); t.After(c.retry) {
				c.retry = t
			}
		}
		return nil, ErrLimited
	case http.StatusOK:
		data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
		if err != nil {
			return nil, err
		}
		var items []Release
		if json.Unmarshal(data, &items) != nil || items == nil {
			return nil, errors.New("invalid release list")
		}
		if page == 1 {
			c.etag, c.first = resp.Header.Get("ETag"), items
		}
		return items, nil
	}
	return nil, errors.New(resp.Status)
}

func (r Release) Package() string {
	suffix := packageSuffix()
	for _, asset := range r.Assets {
		if suffix != "" && asset.Name == "Yohaku-"+r.Tag+"-"+suffix {
			return asset.Name
		}
	}
	return ""
}
