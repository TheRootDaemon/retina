package retina

import (
	"net/url"
	"strings"

	"github.com/chromedp/chromedp"
	"github.com/therootdaemon/retina/logger"
)

type CrawlResult struct {
	Content string   `json:"content"`
	URLs    []string `json:"urls"`
}

func (r *Retina) Crawl(target string) (CrawlResult, error) {
	logger.Info("retina: crawling %s", target)

	if err := chromedp.Do(
		r.ctx,
		chromedp.Navigate(target),
		chromedp.WaitReady(chromedp.CSS("body")),
	); err != nil {
		logger.Error("retina: failed to crawl %s: %v", target, err)
		return CrawlResult{}, err
	}

	content, err := extract(r.ctx, FormatMarkdown)
	if err != nil {
		logger.Error("retina: failed to extract content from %s: %v", target, err)
		return CrawlResult{}, err
	}

	urlsFound, err := chromedp.Run(
		r.ctx,
		chromedp.Evaluate[[]string](`Array.from(document.querySelectorAll('a[href]'), a => a.href).filter(Boolean)`),
	)
	if err != nil {
		logger.Error("retina: failed to extract hyperlinks from %s: %v", target, err)
		return CrawlResult{}, err
	}

	urlsFound = cleanURLs(urlsFound)

	logger.Info("retina: crawl completed: url=%s links=%d", target, len(urlsFound))
	return CrawlResult{
		Content: content,
		URLs:    urlsFound,
	}, nil
}

// cleanURLs removes duplicate, empty,
// and invalid URLs from the provided slice.
// It preserves the order of the first occurrence of each valid URL.
func cleanURLs(urls []string) []string {
	seen := make(map[string]struct{}, len(urls))
	cleanedURLs := make([]string, 0, len(urls))
	for _, rawURL := range urls {
		rawURL = strings.TrimSpace(rawURL)
		if rawURL == "" || !isValidURL(rawURL) {
			continue
		}

		canonical, ok := canonicalURL(rawURL)
		if !ok {
			continue
		}

		if _, ok := seen[canonical]; ok {
			continue
		}

		seen[canonical] = struct{}{}
		cleanedURLs = append(cleanedURLs, canonical)
	}

	return cleanedURLs
}

// isValidURL reports whether rawURL is a valid HTTP or HTTPS URL with a hostname.
func isValidURL(rawURL string) bool {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	switch parsed.Scheme {
	case "http", "https":
		return parsed.Hostname() != ""
	default:
		return false
	}
}

// canonicalURL normalizes a URL for deduplication by removing its fragment,
// converting its scheme and host to lowercase, and removing default ports.
// It returns the canonical URL or false if parsing fails.
func canonicalURL(rawURL string) (string, bool) {
	parsed, err := url.Parse(rawURL)
	if err != nil {
		return "", false
	}

	parsed.Fragment = ""
	parsed.Scheme = strings.ToLower(parsed.Scheme)
	parsed.Host = strings.ToLower(parsed.Host)
	if (parsed.Scheme == "http" && parsed.Port() == "80") ||
		(parsed.Scheme == "https" && parsed.Port() == "443") {
		parsed.Host = strings.TrimSuffix(parsed.Host, ":"+parsed.Port())
	}

	return parsed.String(), true
}
