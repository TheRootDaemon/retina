package retina

import (
	"context"
	"fmt"

	htmltomarkdown "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/chromedp/chromedp"
	"github.com/therootdaemon/retina/logger"
)

// Format is the output format returned by [Retina.Fetch].
type Format string

const (
	// FormatMarkdown returns the page content as Markdown.
	FormatMarkdown Format = "markdown"

	// FormatHTML returns the raw page HTML.
	FormatHTML Format = "html"

	// FormatText returns the visible text of the page.
	FormatText Format = "text"
)

// valid reports whether the format is supported by [Retina.Fetch].
func (f Format) valid() bool {
	switch f {
	case FormatMarkdown, FormatHTML, FormatText:
		return true

	default:
		return false
	}
}

// Fetch navigates to the given URL
// and returns the page content in the requested [Format].
//
// [Retina.SetupBrowser] must be called beforehand.
func (r *Retina) Fetch(url string, format Format) (string, error) {
	logger.Info("retina: fetching %s as %s", url, format)

	if !format.valid() {
		logger.Error("retina: unsupported format %q", format)
		return "", fmt.Errorf("retina: unsupported format %q", format)
	}

	if err := chromedp.Do(
		r.ctx,
		chromedp.Navigate(url),
		chromedp.WaitReady(chromedp.CSS("body")),
	); err != nil {
		logger.Error("retina: failed to fetch %s: %v", url, err)
		return "", err
	}

	content, err := extract(r.ctx, format)
	if err != nil {
		logger.Error("retina: failed to extract %s from %s: %v", format, url, err)
		return "", err
	}

	logger.Info("retina: fetch completed: url=%s format=%s", url, format)
	return content, nil
}

// extract returns the current page content in the given format.
func extract(ctx context.Context, format Format) (string, error) {
	switch format {
	case FormatHTML:
		return chromedp.Run(ctx, chromedp.OuterHTML(chromedp.CSS("html")))

	case FormatText:
		return chromedp.Run(ctx, chromedp.Text(chromedp.CSS("body")))

	case FormatMarkdown:
		html, err := chromedp.Run(ctx, chromedp.OuterHTML(chromedp.CSS("html")))
		if err != nil {
			return "", err
		}

		return htmltomarkdown.ConvertString(html)

	default:
		return "", fmt.Errorf("retina: unsupported format %q", format)
	}
}
