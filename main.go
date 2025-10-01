package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
)

func main() {
	args := os.Args[1:]
	if len(args) < 3 {
		log.Fatalf("not enough arguments provided: %v", args)
	}

	if len(args) > 3 {
		log.Fatalf("too many arguments provided: %v", args)
	}

	rawBaseUrl := args[0]
	fmt.Printf("starting crawl of: %s\n", rawBaseUrl)

	baseUrl, err := url.Parse(rawBaseUrl)
	if err != nil {
		log.Fatalf("issue parsing url: %v", err)
	}

	maxConcurrency, err := strconv.Atoi(args[1])
	if err != nil {
		log.Fatalf("issue parsing int: %v", err)
	}
	maxPagesArg, err := strconv.Atoi(args[2])
	if err != nil {
		log.Fatalf("issue parsing int: %v", err)
	}

	maxPages := int(maxPagesArg)

	cfg := config{
		pages:              make(map[string]PageData),
		baseUrl:            baseUrl,
		mu:                 &sync.Mutex{},
		concurrencyControl: make(chan struct{}, maxConcurrency),
		wg:                 &sync.WaitGroup{},
		maxPages:           maxPages,
	}

	cfg.wg.Go(func() {
		cfg.crawlPage(cfg.baseUrl.String())
	})

	cfg.wg.Wait()

	fmt.Println()
	fmt.Println("===========CREATING REPORT===========")
	writeCsvReport(cfg.pages, "report.csv")
	fmt.Println("===========REPORT CREATED===========")
}

type config struct {
	pages              map[string]PageData
	baseUrl            *url.URL
	mu                 *sync.Mutex
	concurrencyControl chan struct{}
	wg                 *sync.WaitGroup
	maxPages           int
}

func getHtml(rawUrl string) (string, error) {
	fmt.Printf("getting html: %s\n", rawUrl)
	client := &http.Client{}

	request, err := http.NewRequest("GET", rawUrl, nil)
	if err != nil {
		return "", fmt.Errorf("unexpected err: %v", err)
	}

	request.Header.Set("User-Agent", "BootCrawler/1.0")

	res, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("unexpected err: %v", err)
	}

	statusCode := res.StatusCode
	if statusCode >= 400 {
		return "", fmt.Errorf("invalid status code: %d", statusCode)
	}

	contentType := res.Header.Get("content-type")
	if !strings.Contains(contentType, "text/html") {
		return "", fmt.Errorf("invalid content type: %s", contentType)
	}

	returnBytes, err := io.ReadAll(res.Body)
	if err != nil {
		return "", fmt.Errorf("unexpected err: %v", err)
	}

	return string(returnBytes), nil
}

func (cfg *config) crawlPage(rawCurrentUrl string) {
	cfg.concurrencyControl <- struct{}{}
	defer func() {
		<-cfg.concurrencyControl
	}()

	cfg.mu.Lock()
	if len(cfg.pages) >= cfg.maxPages {
		cfg.mu.Unlock()
		return
	}
	cfg.mu.Unlock()

	fmt.Printf("starting CrawlPage: %s\n", rawCurrentUrl)

	currentUrl, err := url.Parse(rawCurrentUrl)
	if err != nil {
		fmt.Printf("unexpected err parsing url: %v", err)
		return
	}

	if currentUrl.Host != cfg.baseUrl.Host {
		return
	}

	normalizedURL, err := normalizeURL(rawCurrentUrl)
	if err != nil {
		fmt.Printf("Error - normalizedURL: %v", err)
		return
	}

	isFirst := cfg.addPageVisit(rawCurrentUrl)
	if !isFirst {
		return
	}

	html, err := getHtml(currentUrl.String())
	if err != nil {
		fmt.Printf("issue getting html: %s\n", currentUrl.String())
		fmt.Printf("err: %v\n", err)
		return
	}

	pageData := extractPageData(html, rawCurrentUrl)
	cfg.setPageData(normalizedURL, pageData)

	links, err := getUrlsFromHtml(html, cfg.baseUrl)
	if err != nil {
		fmt.Printf("issue getting urls from html: %s\n", currentUrl.String())
		fmt.Printf("err: %v\n", err)
		return
	}

	for _, link := range links {
		cfg.wg.Go(func() {
			cfg.crawlPage(link)
		})
	}

}

func (cfg *config) setPageData(normalizedUrl string, pageData PageData) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()
	cfg.pages[normalizedUrl] = pageData
}

func (cfg *config) addPageVisit(normalizedUrl string) (isFirst bool) {
	cfg.mu.Lock()
	defer cfg.mu.Unlock()

	if _, visited := cfg.pages[normalizedUrl]; visited {
		return false
	}

	cfg.pages[normalizedUrl] = PageData{Url: normalizedUrl}
	return true
}
