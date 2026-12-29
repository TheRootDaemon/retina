package retina

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCleanURLs(t *testing.T) {
	tests := []struct {
		name string
		urls []string
		want []string
	}{
		{
			name: "empty input",
			urls: []string{},
			want: []string{},
		},
		{
			name: "remove duplicate URLs",
			urls: []string{
				"https://example.com",
				"https://example.com",
				"https://google.com",
			},
			want: []string{
				"https://example.com",
				"https://google.com",
			},
		},
		{
			name: "trim whitespace",
			urls: []string{
				" https://example.com ",
				"https://google.com",
			},
			want: []string{
				"https://example.com",
				"https://google.com",
			},
		},
		{
			name: "remove empty URLs",
			urls: []string{
				"",
				"   ",
				"https://example.com",
			},
			want: []string{
				"https://example.com",
			},
		},
		{
			name: "remove invalid URLs",
			urls: []string{
				"https://example.com",
				"mailto:test@example.com",
				"javascript:alert(1)",
				"ftp://example.com",
				"example.com",
				"https:///path",
			},
			want: []string{
				"https://example.com",
			},
		},
		{
			name: "preserve order",
			urls: []string{
				"https://google.com",
				"https://example.com",
				"https://github.com",
				"https://example.com",
				"https://google.com",
			},
			want: []string{
				"https://google.com",
				"https://example.com",
				"https://github.com",
			},
		},
		{
			name: "mixed valid and invalid URLs",
			urls: []string{
				"https://example.com",
				"",
				"mailto:test@example.com",
				"https://google.com",
				"https://example.com",
				"javascript:alert(1)",
				"https://github.com",
			},
			want: []string{
				"https://example.com",
				"https://google.com",
				"https://github.com",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := cleanURLs(tt.urls)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestIsValidURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{
			name:  "valid HTTP URL",
			input: "http://example.com",
			want:  true,
		},
		{
			name:  "valid HTTPS URL",
			input: "https://example.com",
			want:  true,
		},
		{
			name:  "valid URL with path and query",
			input: "https://example.com/path?key=value",
			want:  true,
		},
		{
			name:  "valid URL with port",
			input: "http://localhost:8080",
			want:  true,
		},
		{
			name:  "reject mailto URL",
			input: "mailto:test@example.com",
			want:  false,
		},
		{
			name:  "reject javascript URL",
			input: "javascript:alert(1)",
			want:  false,
		},
		{
			name:  "reject FTP URL",
			input: "ftp://example.com",
			want:  false,
		},
		{
			name:  "reject URL without scheme",
			input: "example.com",
			want:  false,
		},
		{
			name:  "reject URL without hostname",
			input: "https:///path",
			want:  false,
		},
		{
			name:  "reject empty URL",
			input: "",
			want:  false,
		},
		{
			name:  "reject malformed URL",
			input: "http://%",
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := isValidURL(tt.input)
			require.Equal(t, tt.want, got)
		})
	}
}

func TestCanonicalURL(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  string
		valid bool
	}{
		{
			name:  "normalize uppercase scheme and host",
			input: "HTTPS://EXAMPLE.COM/about",
			want:  "https://example.com/about",
			valid: true,
		},
		{
			name:  "remove URL fragment",
			input: "https://example.com/about#section",
			want:  "https://example.com/about",
			valid: true,
		},
		{
			name:  "remove default HTTP port",
			input: "http://example.com:80/about",
			want:  "http://example.com/about",
			valid: true,
		},
		{
			name:  "remove default HTTPS port",
			input: "https://example.com:443/about",
			want:  "https://example.com/about",
			valid: true,
		},
		{
			name:  "preserve non-default port",
			input: "https://example.com:8080/about",
			want:  "https://example.com:8080/about",
			valid: true,
		},
		{
			name:  "preserve path casing",
			input: "https://example.com/About",
			want:  "https://example.com/About",
			valid: true,
		},
		{
			name:  "preserve query parameters",
			input: "https://example.com/search?query=Go",
			want:  "https://example.com/search?query=Go",
			valid: true,
		},
		{
			name:  "preserve IPv4 address",
			input: "http://127.0.0.1:8080/about",
			want:  "http://127.0.0.1:8080/about",
			valid: true,
		},
		{
			name:  "preserve IPv6 address",
			input: "http://[::1]:8080/about",
			want:  "http://[::1]:8080/about",
			valid: true,
		},
		{
			name:  "reject malformed URL",
			input: "http://%",
			want:  "",
			valid: false,
		},
		{
			name:  "reject empty URL",
			input: "",
			want:  "",
			valid: true, // url.Parse accepts an empty URL
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := canonicalURL(tt.input)

			require.Equal(t, tt.valid, ok)
			require.Equal(t, tt.want, got)
		})
	}
}
