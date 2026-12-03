package parser

import (
	"net/url"
	"testing"
)

func TestCleanUrl(t *testing.T) {
	base, _ := url.Parse("https://example.com/blog/post.html")

	tests := []struct {
		name   string
		href   string
		want   string
		wantOk bool
	}{
		{"absolute", "https://example.com/about", "https://example.com/about", true},
		{"root-relative", "/about", "https://example.com/about", true},
		{"page-relative", "other.html", "https://example.com/blog/other.html", true},
		{"parent dir", "../contact", "https://example.com/contact", true},
		{"strips fragment", "/about#team", "https://example.com/about", true},
		{"trailing slash", "/about/", "https://example.com/about", true},
		{"root keeps slash", "https://example.com", "https://example.com/", true},
		{"lowercases host", "https://EXAMPLE.com/About", "https://example.com/About", true},
		{"default port", "https://example.com:443/x", "https://example.com/x", true},
		{"protocol-relative", "//cdn.example.com/a.js", "https://cdn.example.com/a.js", true},
		{"mailto rejected", "mailto:a@b.com", "", false},
		{"javascript rejected", "javascript:void(0)", "", false},
		{"empty rejected", "   ", "", false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok := CleanUrl(tc.href, base)
			if ok != tc.wantOk || got != tc.want {
				t.Errorf("CleanUrl(%q) = (%q, %v), want (%q, %v)", tc.href, got, ok, tc.want, tc.wantOk)
			}
		})
	}
}
