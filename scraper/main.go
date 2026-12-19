package main

import (
	"encoding/json"
	"flag"
	"fmt"
	p "github.com/KaiHodges/dead-links-webscraper/scraper/internal/parser"
	inp "github.com/KaiHodges/dead-links-webscraper/scraper/internal/urlutil"
	"log"
	"net/http"
	u "net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

// errorValue (valid/404/500 etc.), location (internal/external)
type UrlStatus struct {
	errorValue string
	isInternal bool
	foundOn    string
}

var client = &http.Client{Timeout: 10 * time.Second}

// A link from one page to another URL, identified by its two ends
type edge struct {
	from, to string
}

type MapContainer struct {
	mu     *sync.Mutex
	urlMap map[string]UrlStatus
	edges  map[edge]struct{} // every link found, also links to URLs already seen
}

// Link is one entry in the --json output. Status is an HTTP status code,
// or an error message if the URL could not be reached.
type Link struct {
	From   string `json:"from"`
	To     string `json:"to"`
	Status string `json:"status"`
}

// Broker to handle channels, contains slice for dynamically sizeable storage of links
// to be able to handle unforeseen increases. In place to compensate for statically sized channels
func channelBroker(discovered <-chan string, toFetch chan<- string, done <-chan int) {
	var urlCache []string
	urlCache = make([]string, 0, 4)
	for {
		if len(urlCache) == 0 {
			select {
			case url := <-discovered:
				urlCache = append(urlCache, url)
			case <-done:
				close(toFetch)
				return
			}
		} else {
			select {
			case url := <-discovered:
				urlCache = append(urlCache, url)
			case toFetch <- urlCache[0]:
				urlCache = urlCache[1:]
			case <-done:
				close(toFetch)
				return
			}
		}
	}
}

// Function for watching goroutine for correct termination behaviour,
// needed to discern whether set of available links temporarily
// empty or truly no more links left to search
func watcher(wg *sync.WaitGroup, channel chan int) {
	wg.Wait()
	close(channel)
}

func record(mc MapContainer, url, status string, internal bool) {
	mc.mu.Lock()
	s := mc.urlMap[url]
	s.errorValue, s.isInternal = status, internal
	mc.urlMap[url] = s
	mc.mu.Unlock()
}

// Crawling workers, reads URLS from toFetch, fetches them, checks status
// of the URL and parses the found links if link is internal. Found links
// are placed on discovered channel.
func worker(wg *sync.WaitGroup, disc chan string, toFetch chan string, baseURL string, mapCont MapContainer) {
	for url := range toFetch { // for every url in toFetch

		if inp.IsInternal(url, baseURL) { // if url is internal, do the following
			resp, err := client.Get(url)
			if err != nil {
				record(mapCont, url, err.Error(), true) // update map values
				wg.Done()
				continue
			}
			status := p.GetStatus(resp)

			pageURL, _ := u.Parse(url)
			var links []string
			if resp.StatusCode < 300 && strings.Contains(resp.Header.Get("Content-Type"), "text/html") {
				if doc, err := p.GetHtml(resp); err == nil {
					links = p.FindUrls(doc)
				}
			}
			resp.Body.Close()

			var winners []string
			for _, href := range links {
				clean, ok := p.CleanUrl(href, pageURL)
				if !ok {
					continue
				}

				mapCont.mu.Lock()
				mapCont.edges[edge{url, clean}] = struct{}{}
				if _, seen := mapCont.urlMap[clean]; !seen {
					mapCont.urlMap[clean] = UrlStatus{errorValue: "pending", foundOn: url}
					winners = append(winners, clean)
				}
				mapCont.mu.Unlock()
			}

			record(mapCont, url, status, true)

			for _, c := range winners {
				wg.Add(1)
				disc <- c
			}
			wg.Done()
		} else {
			// external links are tested for status but not crawled further by searching for links & adding them to the discovered channel
			resp, err := client.Get(url)
			if err != nil {
				record(mapCont, url, err.Error(), false)
				wg.Done()
				continue
			}

			record(mapCont, url, p.GetStatus(resp), false)
			resp.Body.Close()
			wg.Done()
		}
	}
}

// Crawls the site at baseURL and returns once every reachable link is checked
func crawl(baseURL string) MapContainer {
	// urlMap stores the visited URLs
	// KEY=URL, VALUE: errorValue (valid/404/500 etc.), location (internal/external)
	var wg sync.WaitGroup
	mapCont := MapContainer{&sync.Mutex{}, make(map[string]UrlStatus), make(map[edge]struct{})}

	discovered := make(chan string, 1024)
	toFetch := make(chan string, 1024)
	done := make(chan int)
	workerCount := 16

	mapCont.urlMap[baseURL] = UrlStatus{errorValue: "pending", foundOn: "start URL"}
	wg.Add(1)
	discovered <- baseURL

	go channelBroker(discovered, toFetch, done)
	for range workerCount {
		go worker(&wg, discovered, toFetch, baseURL, mapCont)
	}
	go watcher(&wg, done)
	<-done

	return mapCont
}

// Lists every link found, sorted so that the output is the same on every run
func linkGraph(mc MapContainer) []Link {
	links := make([]Link, 0, len(mc.edges))
	for e := range mc.edges {
		links = append(links, Link{e.from, e.to, mc.urlMap[e.to].errorValue})
	}
	sort.Slice(links, func(i, j int) bool {
		if links[i].From != links[j].From {
			return links[i].From < links[j].From
		}
		return links[i].To < links[j].To
	})
	return links
}

func printDead(mc MapContainer) {
	var dead []string
	for link, s := range mc.urlMap {
		if code, err := strconv.Atoi(s.errorValue); err != nil || code >= 400 {
			dead = append(dead, link)
		}
	}
	sort.Strings(dead)
	for _, link := range dead {
		s := mc.urlMap[link]
		fmt.Printf("%s  %s  (found on %s)\n", s.errorValue, link, s.foundOn)
	}
	fmt.Printf("\nChecked %d links, %d dead.\n", len(mc.urlMap), len(dead))
}

func main() {
	asJSON := flag.Bool("json", false, "print every link found as JSON instead of listing the dead ones")
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "usage: ./scraper [--json] <url>   e.g. ./scraper https://example.com")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}
	input := flag.Arg(0)
	if !inp.IsUrl(input) {
		fmt.Fprintf(os.Stderr, "%s is not a valid URL, e.g. https://example.com\n", input)
		os.Exit(1)
	}

	parsedBase, err := u.Parse(input)
	if err != nil {
		log.Panic("seed URL wont parse: " + err.Error())
	}
	baseURL, ok := p.CleanUrl(input, parsedBase)
	if !ok {
		log.Panic("seed URL rejected by CleanUrl")
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetEscapeHTML(false) // keep & in URLs readable
		enc.SetIndent("", "  ")
		if err := enc.Encode(linkGraph(crawl(baseURL))); err != nil {
			log.Fatal(err)
		}
		return
	}

	fmt.Println("Crawling", input, "...")
	printDead(crawl(baseURL))
}
