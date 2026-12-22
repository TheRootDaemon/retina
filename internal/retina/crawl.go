package retina

import (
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

	links, err := chromedp.Run(
		r.ctx,
		chromedp.Evaluate[[]string](`Array.from(document.querySelectorAll('a[href]'), a => a.href).filter(Boolean)`),
	)
	if err != nil {
		logger.Error("retina: failed to extract hyperlinks from %s: %v", url, err)
		return CrawlResult{}, err
	}

	logger.Info("retina: crawl completed: url=%s links=%d", url, len(links))
	return CrawlResult{
		Content:    content,
		HyperLinks: links,
	}, nil
}
