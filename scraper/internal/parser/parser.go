package html

import (
	"net/http"
	"golang.org/x/net/html"
	"golang.org/x/net/html/atom"
	"strconv"
	"net/url"
	"strings"
)

func GetHtml(resp *http.Response) *html.Node {
	doc, err := html.Parse(resp.Body) 
	if err != nil {
	}
	return doc 
}

func GetStatus(resp *http.Response) string {
	return strconv.Itoa(resp.StatusCode)
} 

func CleanUrl(href string, base *url.URL) (string, bool) {
	href = strings.TrimSpace(href)
	if href == "" {
		return "", false // href="" 
	}

	ref, err := url.Parse(href)
	if err != nil {
		return "", false // malformed, skip
	}

	// Resolve relative refs (/about, ../x, page.html, //cdn...) against the page.
	abs := base.ResolveReference(ref)

	// Strip the fragment — never sent to the server, pure noise for dedup.
	abs.Fragment = ""
	abs.RawFragment = ""

	// Only http/https are fetchable. Drops mailto:, tel:, javascript:, data:, …
	if abs.Scheme != "http" && abs.Scheme != "https" {
		return "", false
	}

	// Host is case-insensitive — lowercase it. Path and query are NOT
	// case-insensitive, so leave them exactly as-is.
	abs.Host = strings.ToLower(abs.Host)

	// Default ports are equivalent to no port: :80 for http, :443 for https.
	if (abs.Scheme == "http" && abs.Port() == "80") ||
		(abs.Scheme == "https" && abs.Port() == "443") {
		abs.Host = abs.Hostname() // strips the port
	}

	// Trailing slash: treat /page and /page/ as the same resource.
	// Collapse trailing slashes, but keep the root as "/".
	abs.Path = strings.TrimRight(abs.Path, "/")
	if abs.Path == "" {
		abs.Path = "/"
	}

	return abs.String(), true
}

func FindUrls(doc *html.Node) []string {
	var urls []string 
	for n:= range doc.Descendants() {
		if n.Type == html.ElementNode && n.DataAtom == atom.A {
			for _, a := range n.Attr {
				if a.Key == "href" {
					urls = append(urls, a.Val)
					break
				}
			}
		}
	} 
	return urls 
}
