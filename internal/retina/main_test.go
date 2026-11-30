package retina

import (
	"context"
	_ "embed"
	"fmt"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/chromedp/chromedp/device"
	"github.com/chromedp/chromedp/remote"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

var (
	// retinaBaseURL is the container-accessible address of the fixture server.
	// Chrome uses this URL to navigate to the test pages.
	retinaBaseURL string

	//go:embed scripts/retina.js
	retinaScrapeScript string

	//go:embed fixtures/retina_search_results.html
	retinaSearchResults string

	chrome testcontainers.Container

	// browserURL is the host-accessible Chrome DevTools Protocol (CDP) endpoint.
	// chromedp uses it to control the remote Chrome instance.
	browserURL string

	testServer *httptest.Server
)

type testSearchEngine struct{}

func (*testSearchEngine) Name() string { return "retina" }

func (*testSearchEngine) BaseURL() string { return retinaBaseURL }

func (*testSearchEngine) SearchURL(query string) string {
	params := url.Values{
		"q": {query},
	}

	return retinaBaseURL + "?" + params.Encode()
}

func (*testSearchEngine) ScrapeScript() string {
	return evaluateModule(retinaScrapeScript)
}

func TestMain(m *testing.M) {
	ctx := context.Background()

	// start the fixture server on the host,
	// serves the fixture HTML independently of the chrome container
	testServer = httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = w.Write([]byte(retinaSearchResults))
		},
	))

	// chrome runs inside a container,
	// so it cannot access the host's 127.0.0.1 directly
	// HostAccessPorts configures an SSH relay
	// that exposes this host port to the container through HostInternal
	hostPort := testServer.Listener.Addr().(*net.TCPAddr).Port
	retinaBaseURL = fmt.Sprintf("http://%s:%d", testcontainers.HostInternal, hostPort)
	testServer.URL = retinaBaseURL

	chrome, err := chromeContainer(ctx, hostPort)
	if err != nil {
		testServer.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	fail := func(err error) {
		_ = chrome.Terminate(ctx)
		testServer.Close()
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}

	// retrieve the host-mapped port for Chrome's CDP endpoint
	// used by the test processes to control Chrome,
	// not by Chrome to fetch fixture pages
	host, err := chrome.Host(ctx)
	if err != nil {
		fail(err)
	}

	port, err := chrome.MappedPort(ctx, "9222/tcp")
	if err != nil {
		fail(err)
	}

	browserURL = fmt.Sprintf("http://%s:%s", host, port.Port()) + "/"

	code := m.Run()

	_ = chrome.Terminate(ctx)
	testServer.Close()
	os.Exit(code)
}

func chromeContainer(
	ctx context.Context,
	hostPort int,
) (testcontainers.Container, error) {
	dockerfile := testcontainers.FromDockerfile{
		Context:    "../../containers/chromedp",
		Dockerfile: "Dockerfile",
	}

	waitStrategy := wait.ForHTTP("/json/version").
		WithPort("9222/tcp").
		WithStartupTimeout(60 * time.Second)

	containerRequest := testcontainers.ContainerRequest{
		FromDockerfile: dockerfile,
		ExposedPorts:   []string{"9222/tcp"},

		// expose the host's fixture server port to Chrome
		// through the Testcontainers SSH relay (host.testcontainers.internal)
		HostAccessPorts: []int{hostPort},
		WaitingFor:      waitStrategy,
	}

	request := testcontainers.GenericContainerRequest{
		ContainerRequest: containerRequest,
		Started:          true,
	}

	return testcontainers.GenericContainer(ctx, request)
}

func setupRetina(t *testing.T) *Retina {
	t.Helper()
	return setupRetinaWith(t, New())
}

func setupRetinaWith(t *testing.T, r *Retina) *Retina {
	t.Helper()

	// connects to the already-running remote Chrome instance through CDP,
	// allocator discovers chrome's WebSocket debugger endpoint
	allocCtx, allocCancel := remote.NewAllocator(context.Background(), browserURL)
	ctx, timeoutCancel := context.WithTimeout(allocCtx, r.timeout)
	taskCtx, taskCancel := chromedp.NewContext(ctx)

	r.ctx = taskCtx
	r.cancel = func() {
		taskCancel()
		timeoutCancel()
		allocCancel()
	}
	t.Cleanup(r.Close)

	require.NoError(t, emulateBrowser(taskCtx, r))

	return r
}

func emulateBrowser(ctx context.Context, r *Retina) error {
	return chromedp.Do(
		ctx,
		chromedp.Emulate(device.Info{
			UserAgent: r.userAgent,
			Width:     int64(r.width),
			Height:    int64(r.height),
			Scale:     1,
		}),
	)
}
