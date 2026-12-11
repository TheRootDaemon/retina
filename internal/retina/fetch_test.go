package retina

import (
	"context"
	"testing"

	"github.com/chromedp/chromedp"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRetinaFetch_Success(t *testing.T) {
	r := setupRetina(t)

	got, err := r.Fetch(fixtureBaseURL+"/fetch", FormatMarkdown)

	require.NoError(t, err)
	assert.Contains(t, got, "Retina")
	assert.NotContains(t, got, "<h1>")
}

func TestRetinaFetch_UnsupportedFormat(t *testing.T) {
	r := setupRetina(t)

	got, err := r.Fetch("http://127.0.0.1:1/", Format("pdf"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported format")
	assert.Empty(t, got)
}

func TestRetinaFetch_NavigationError(t *testing.T) {
	r := setupRetina(t)

	got, err := r.Fetch("http://127.0.0.1:1/", FormatMarkdown)

	assert.Error(t, err)
	assert.Empty(t, got)
}

func TestRetinaExtract(t *testing.T) {
	r := setupRetina(t)

	require.NoError(t, chromedp.Do(
		r.ctx,
		chromedp.Navigate(fixtureBaseURL+"/fetch"),
		chromedp.WaitReady(chromedp.CSS("body")),
	))

	tests := []struct {
		name    string
		format  Format
		want    []string
		notWant []string
	}{
		{
			name:    "markdown",
			format:  FormatMarkdown,
			want:    []string{"Retina", "A Pair of Eyes"},
			notWant: []string{"<h1>"},
		},
		{
			name:   "html",
			format: FormatHTML,
			want:   []string{"<html", "<h1>Retina</h1>"},
		},
		{
			name:    "text",
			format:  FormatText,
			want:    []string{"Retina", "A Pair of Eyes"},
			notWant: []string{"<h1>"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := extract(r.ctx, tt.format)

			require.NoError(t, err)

			for _, want := range tt.want {
				assert.Contains(t, got, want)
			}

			for _, notWant := range tt.notWant {
				assert.NotContains(t, got, notWant)
			}
		})
	}
}

func TestRetinaExtract_UnsupportedFormat(t *testing.T) {
	got, err := extract(context.Background(), Format("pdf"))

	require.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported format")
	assert.Empty(t, got)
}

func TestRetinaExtract_ContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	got, err := extract(ctx, FormatHTML)

	assert.Error(t, err)
	assert.Empty(t, got)
}
