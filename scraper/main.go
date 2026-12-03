package main

import (
	"os"
	"fmt"
	"log"
	"net/http"
	"sync"
	u "net/url"
	inp "github.com/KaiHodges/dead-links-webscraper/scraper/cmd/input"
	p "github.com/KaiHodges/dead-links-webscraper/scraper/internal/parser"
)

 //errorValue (valid/404/500 etc.), location (internal/external)
type UrlStatus struct {
	errorValue string
	isInternal bool 
}

type MapContainer struct {
	mu *sync.Mutex
	urlMap map[string]UrlStatus
}

// Broker to handle channels, contains slice for dynamically sizeable storage of links
// to be able to handle unforeseen increases. In place to compensate for statically sized channels
func channelBroker(discovered <-chan string, toFetch chan<- string, done <-chan int) {
	var urlCache []string 
	urlCache = make([]string, 0, 4)
	for {
		if len(urlCache) == 0 {
			fmt.Println("broker, cache empty")
			select {
			case url := <-discovered: 
				urlCache = append(urlCache, url)
				fmt.Printf("first link read: %s\n", url)
			case <-done: 
				fmt.Println("terminating1")
				close(toFetch)
				return
			}
		} else {
			select {
			case url := <-discovered:
				fmt.Println("broker discovered link")
				urlCache = append(urlCache, url)
			case toFetch<- urlCache[0]:
				fmt.Printf("new link fetchable: %s\n", urlCache[0])
				urlCache = urlCache[1:]
			case <-done: 
				fmt.Println("terminating2")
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
	fmt.Println("watcher closing channel")
	close(channel)
}

func record(mc MapContainer, url, status string, internal bool) {
	mc.mu.Lock()
	mc.urlMap[url] = UrlStatus{errorValue: status, isInternal: internal}
	mc.mu.Unlock()
}

// Crawling workers, reads URLS from toFetch, fetches them, checks status
// of the URL and parses the found links if link is internal. Found links 
// are placed on discovered channel. 
func worker(wg *sync.WaitGroup, disc chan string, toFetch chan string, baseURL string, mapCont MapContainer) {
	for url := range toFetch { // for every url in toFetch 

		if inp.IsInternal(url, baseURL) { // if url is internal, do the following 
			resp, err := http.Get(url)
			if err != nil {
				record(mapCont, url, err.Error(), true) // update map values 
				wg.Done()
				continue
			}
			status := p.GetStatus(resp)

			pageURL, _ := u.Parse(url)
			n:= p.GetHtml(resp)
			resp.Body.Close()

			var winners []string 
			for _, href := range p.FindUrls(n) {
				clean, ok := p.CleanUrl(href, pageURL)
				if !ok { continue }
				
				mapCont.mu.Lock()
				if _, seen := mapCont.urlMap[clean]; !seen {
					mapCont.urlMap[clean] = UrlStatus{errorValue: "pending"}
					winners = append(winners, clean)
				}
				mapCont.mu.Unlock()
			}
			
			record(mapCont, url, status , true)

			for _,  c := range winners {
				wg.Add(1)
				disc <- c 
			}
			wg.Done()
		} else {
			// external links are tested for status but not crawled further by searching for links & adding them to the discovered channel
			resp, err := http.Get(url)  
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



func main() {
	//input := inp.ReadInput()
	input := os.Args[1]
  if inp.IsUrl(input) {
		fmt.Println("Valid URL, beginning to scrape...")
	} else {
		fmt.Printf("%s is not a valid URL, must follow a format such as: 'http://google.com' \n", input)
		fmt.Println("usage example: ./scraper https://google.com")
		log.Panic("Wrong URL format.")
	}

	// Map to access and store the visited URLs
  // KEY=URL, VALUE: errorValue (valid/404/500 etc.), location (internal/external)
	var urlMap = make(map[string]UrlStatus)
	var wg sync.WaitGroup
	var mu sync.Mutex 
	baseURL := input
	mapCont := MapContainer{&mu,urlMap}
	
	discovered := make(chan string, 1024)
	toFetch := make(chan string, 1024) 
	done := make(chan int)
	workerCount := 16

	parsedBase, err := u.Parse(baseURL)
	if err != nil {
		log.Panic("seed URL wont parse: " + err.Error())
	}

	clean, ok := p.CleanUrl(baseURL, parsedBase)
	if !ok {
		log.Panic("seed URL rejected by CleanUrl")

	}
	mapCont.urlMap[clean] = UrlStatus{errorValue: "pending"}	
	wg.Add(1)
	discovered <- baseURL

	go channelBroker(discovered, toFetch, done)
	for i := range workerCount {
		fmt.Printf("creating worker %v \n",  i)
		go worker(&wg,discovered, toFetch, baseURL, mapCont)
	}
	go watcher(&wg, done)
	<-done 
	
	for k, v := range mapCont.urlMap {
		var internalStatus string 
		if v.isInternal {
			internalStatus = "internal"
		} else {internalStatus = "external"} 
		fmt.Printf("Link: %s returns value: %s and is: %s\n", k, v.errorValue, internalStatus )
	}


}
