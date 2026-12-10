package retina

import (
	"net/url"
	"testing"

	"github.com/stretchr/testify/assert"
)

type stubSearchEngine struct {
	url    string
	script string
}

func (*stubSearchEngine) Name() string { return "stub" }

func (e *stubSearchEngine) BaseURL() string { return e.url }

func (e *stubSearchEngine) SearchURL(string) string { return e.url }

func (e *stubSearchEngine) ScrapeScript() string { return e.script }

type testSearchEngine struct{}

func (*testSearchEngine) Name() string { return "retina" }

func (*testSearchEngine) BaseURL() string { return fixtureBaseURL + "/search" }

func (*testSearchEngine) SearchURL(query string) string {
	params := url.Values{
		"q": {query},
	}

	return fixtureBaseURL + "/search?" + params.Encode()
}

func (*testSearchEngine) ScrapeScript() string {
	return evaluateModule(retinaScrapeScript)
}

func TestRetinaSearch_Success(t *testing.T) {
	engine := &testSearchEngine{}

	r := setupRetina(t)
	results, err := r.Search(engine, "retina")

	assert.Nil(t, err)
	assert.Equal(t, 3, len(results))
}

func TestRetinaSearch_InvalidResultType(t *testing.T) {
	r := setupRetina(t)

	engine := &stubSearchEngine{
		url: fixtureBaseURL,
		script: `export default function scrape() {
			({ message: "not an array" })
		}`,
	}

	results, err := r.Search(engine, "retina")
	assert.Error(t, err)
	assert.Nil(t, results)
}

func TestRetinaSearch_NavigationError(t *testing.T) {
	r := setupRetina(t)

	engine := &stubSearchEngine{
		url:    "http://127.0.0.1:1/",
		script: "[]",
	}

	results, err := r.Search(engine, "retina")
	assert.Error(t, err)
	assert.Nil(t, results)
}

func TestRetinaSearch_ExtractionError(t *testing.T) {
	r := setupRetina(t)

	engine := &stubSearchEngine{
		url:    fixtureBaseURL + "/search",
		script: `(() => { throw new Error("scraper failed"); })()`,
	}

	results, err := r.Search(engine, "retina")
	assert.Error(t, err)
	assert.Nil(t, results)
}
