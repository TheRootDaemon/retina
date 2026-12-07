package retina

import (
	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/chromedp/chromedp"
	"github.com/therootdaemon/retina/logger"
)

// Fetch navigates to the given URL
// and returns the page content as markdown.
//
// [Retina.SetupBrowser] must be called beforehand.
func (r *Retina) Fetch(url string) (string, error) {
	logger.Info("retina: fetching %s", url)

	if err := chromedp.Do(
		r.ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady("body"),
	); err != nil {
		logger.Error("retina: failed to fetch %s: %v", url, err)
		return "", err
	}

	html, err := chromedp.Run(r.ctx, chromedp.OuterHTML("html"))
	if err != nil {
		logger.Error("retina: failed to extract html %s: %v", url, err)
		return "", err
	}

	md, err := htmltomarkdown.ConvertString(html)
	if err != nil {
		logger.Error("retina: failed to convert html to markdown: %v", err)
		return "", err
	}

	logger.Info("retina: fetch completed: url=%s", url)
	return md, nil
}
