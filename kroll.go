package main

import (
	"io"
	"strings"
	"fmt"
	"log"
	"net/http"
	"net/url"
)


func getHTML(rawURL string) (string, error) {
	client := &http.Client{}
	url := rawURL

	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "KrollBot/1.0")

	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()


	if resp.StatusCode >= 400 {
		return "", fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if !strings.Contains(contentType, "text/html") {
		return "", fmt.Errorf("got non-HTML response: %s", contentType)
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	body := string(bodyBytes)
	// log.Printf("Fetched html: %s", body)
	return body, nil
}


func crawlPage(rawBaseURL, rawCurrentURL string, pages map[string]int) {
	baseURL, err := url.Parse(rawBaseURL)
	if err != nil {
		log.Printf("Couldn't parse base URL %q: %v", rawBaseURL, err)
		return
	}
	currentURL, err := url.Parse(rawCurrentURL)
	if err != nil {
		log.Printf("Couldn't parse current URL %q: %v", rawCurrentURL, err)
		return
	}

	if currentURL.Hostname() != baseURL.Hostname() {
		return 
	}

	normalizedURL, err := normalizeURL(rawCurrentURL)
	if err != nil {
		log.Printf("Couldn't normalize current URL %q: %v", rawCurrentURL, err)
		return
	}

	if _, ok := pages[normalizedURL]; ok {
		pages[normalizedURL]++
		return
	}
	pages[normalizedURL] = 1

	log.Printf("Crawling %s", rawCurrentURL)

	htmlBody, err := getHTML(rawCurrentURL)
	if err != nil {
		log.Printf("Couldn't get HTML for %q: %v", rawCurrentURL, err)
		return
	}

	urls, err := getURLsFromHTML(htmlBody, baseURL)
	if err != nil {
		log.Printf("Couldn't get URLs from HTML for %q: %v", baseURL, err)
		return
	}

	for _, u := range urls {
		crawlPage(rawBaseURL, u, pages)
	}
}