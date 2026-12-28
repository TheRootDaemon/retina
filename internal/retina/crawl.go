package retina

import (
	"net/url"
	"strings"

	"github.com/chromedp/chromedp"
	"github.com/therootdaemon/retina/logger"
)

type CrawlResult struct {
	Content    string   `json:"content"`
	HyperLinks []string `json:"hyperlinks"`
}

func (r *Retina) Crawl(url string) (CrawlResult, error) {
	logger.Info("retina: crawling %s", url)

	if err := chromedp.Do(
		r.ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady(chromedp.CSS("body")),
	); err != nil {
		logger.Error("retina: failed to crawl %s: %v", url, err)
		return CrawlResult{}, err
	}

	content, err := extract(r.ctx, FormatMarkdown)
	if err != nil {
		logger.Error("retina: failed to extract content from %s: %v", url, err)
		return CrawlResult{}, err
	}

	urls, err := chromedp.Run(
		r.ctx,
		chromedp.Evaluate[[]string](`Array.from(document.querySelectorAll('a[href]'), a => a.href).filter(Boolean)`),
	)
	if err != nil {
		logger.Error("retina: failed to extract hyperlinks from %s: %v", url, err)
		return CrawlResult{}, err
	}

	urls = cleanURLs(urls)

	logger.Info("retina: crawl completed: url=%s links=%d", url, len(urls))
	return CrawlResult{
		Content:    content,
		HyperLinks: urls,
	}, nil
}

// cleanURLs removes duplicate, empty,
// and invalid URLs from the provided slice.
// It preserves the order of the first occurrence of each valid URL.
func cleanURLs(urls []string) []string {
	seen := make(map[string]struct{}, len(urls))
	cleanedURLs := make([]string, 0, len(urls))
	for _, hyperlink := range urls {
		hyperlink = strings.TrimSpace(hyperlink)
		if hyperlink == "" || !isValidURL(hyperlink) {
			continue
		}

		if _, ok := seen[hyperlink]; ok {
			continue
		}

		seen[hyperlink] = struct{}{}
		cleanedURLs = append(cleanedURLs, hyperlink)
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
