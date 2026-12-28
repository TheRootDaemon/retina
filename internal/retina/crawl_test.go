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
