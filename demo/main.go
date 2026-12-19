// Serves a small made-up café website to try the crawler on. Links to pages
// that are not in the map are the site's dead links.
package main

import (
	"fmt"
	"log"
	"net/http"
)

// KEY=page, VALUE: the pages it links to
var pages = map[string][]string{
	"/": {"/about", "/blog", "/contact", "/events", "/guides", "/menu", "/shop"},

	"/about":         {"/about/history", "/about/press", "/about/team"}, // press is dead
	"/about/history": {"/blog/new-roaster"},
	"/about/team":    {},

	"/blog":             {"/blog/archive", "/blog/autumn-menu", "/blog/cold-brew", "/blog/new-roaster", "/blog/opening-day"}, // archive is dead
	"/blog/autumn-menu": {"/menu/pastries"},
	"/blog/cold-brew":   {"/guides/filter"},
	"/blog/new-roaster": {"/shop/beans"},
	"/blog/opening-day": {},

	"/contact":       {"/contact/hours"},
	"/contact/hours": {},

	"/events":           {"/events/latte-art", "/events/tasting"},
	"/events/latte-art": {"/guides/espresso"},
	"/events/tasting":   {},

	"/guides":          {"/guides/espresso", "/guides/filter", "/guides/grinding", "/guides/water"},
	"/guides/espresso": {"/guides/grinding"},
	"/guides/filter":   {},
	"/guides/grinding": {"/shop/grinders"},
	"/guides/water":    {},

	"/menu":          {"/menu/coffee", "/menu/lunch", "/menu/pastries", "/menu/specials", "/menu/tea"}, // specials is dead
	"/menu/coffee":   {"/shop/beans"},
	"/menu/lunch":    {},
	"/menu/pastries": {},
	"/menu/tea":      {},

	"/shop":       {"/shop/beans", "/shop/grinders", "/shop/mugs"}, // grinders is dead
	"/shop/beans": {},
	"/shop/mugs":  {},
}

func servePage(w http.ResponseWriter, r *http.Request) {
	links, ok := pages[r.URL.Path]
	if !ok {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, "<!DOCTYPE html>\n<title>Demo café</title>\n<h1>%s</h1>\n<ul>\n", r.URL.Path)
	for _, link := range links {
		fmt.Fprintf(w, "<li><a href=\"%s\">%s</a></li>\n", link, link)
	}
	fmt.Fprintln(w, "</ul>")
}

func main() {
	const addr = "localhost:8080"
	fmt.Println("Serving the demo site on http://" + addr)
	log.Fatal(http.ListenAndServe(addr, http.HandlerFunc(servePage)))
}
