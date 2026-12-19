package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

func TestLinkGraph(t *testing.T) {
	pages := map[string]string{
		"/":  `<a href="/a">a</a> <a href="/b">b</a> <a href="/b#top">b again</a>`,
		"/a": `<a href="/b">b</a> <a href="/missing">missing</a> <a href="mailto:x@example.com">mail</a>`,
		"/b": `<a href="/">home</a> <a href="/missing">missing</a>`,
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, ok := pages[r.URL.Path]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprint(w, body)
	}))
	defer srv.Close()

	// /b and /missing are linked from two pages each, and both links must be listed.
	want := []Link{
		{srv.URL + "/", srv.URL + "/a", "200"},
		{srv.URL + "/", srv.URL + "/b", "200"},
		{srv.URL + "/a", srv.URL + "/b", "200"},
		{srv.URL + "/a", srv.URL + "/missing", "404"},
		{srv.URL + "/b", srv.URL + "/", "200"},
		{srv.URL + "/b", srv.URL + "/missing", "404"},
	}
	if got := linkGraph(crawl(srv.URL + "/")); !slices.Equal(got, want) {
		t.Errorf("linkGraph() =\n%v\nwant\n%v", got, want)
	}
}

func TestLinkGraphUnreachable(t *testing.T) {
	closed := httptest.NewServer(http.NotFoundHandler())
	closed.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<a href="%s/">gone</a>`, closed.URL)
	}))
	defer srv.Close()

	got := linkGraph(crawl(srv.URL + "/"))
	if len(got) != 1 || got[0].To != closed.URL+"/" || got[0].Status == "" || got[0].Status == "pending" {
		t.Errorf("linkGraph() = %v, want one link with an error message as status", got)
	}
}
