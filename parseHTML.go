package main

import (
	"log"
	"strings"
	"net/url"

	"github.com/PuerkitoBio/goquery"
)

type PageData struct {
	URL 	  			string
	H1        			string
	FirstParagraph 	    string
	OutgoingLinks     []string
	ImageURLs	      []string
}

func getH1FromHTML(html string) string {
	// Load the HTML document
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal(err)
	}
	h1 := doc.Find("h1").First().Text()
	return h1
}


func getFirstParagraphFromHTML(html string) string {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		log.Fatal()
	}

	main := doc.Find("main")

	if main.Length() > 0 {
		firstParagraph := main.Find("p").First().Text()
		if firstParagraph != "" {
			return firstParagraph
		}
	}
	firstParagraph := doc.Find("p").First().Text()
	return firstParagraph
}

func getURLsFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	urls := []string{}
	doc.Find("a").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if exists {
			parsedURL, err := url.Parse(strings.TrimSpace(href))
			if err != nil {
				log.Printf("couldn't parse href %q: %v", href, err)
				return
			}
			resolvedURL := baseURL.ResolveReference(parsedURL)
			urls = append(urls, resolvedURL.String())
		}
	})
	return urls, nil
}


func getImagesFromHTML(htmlBody string, baseURL *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}
	
	images := []string{}
	doc.Find("img").Each(func(_ int, s *goquery.Selection) {
		src, exists := s.Attr("src")
		if exists {
			parsedURL, err := url.Parse(src)
			if err != nil {
				log.Printf("couldn't parse src %q: %v", src, err)
				return
			}
			resolvedURL := baseURL.ResolveReference(parsedURL)
			images = append(images, resolvedURL.String())
		}
	})
	return images, nil
}


func extractPageData(html, pageURL string) PageData {
	h1 := getH1FromHTML(html)
	firstParagraph := getFirstParagraphFromHTML(html)
	
	parsedURL, err := url.Parse(pageURL)
	if err != nil {
		return PageData{
			URL:             pageURL,
			H1:              h1,
			FirstParagraph: firstParagraph,
			OutgoingLinks:  nil,
			ImageURLs:     nil,
		}
	}

	outgoingLinks, err := getURLsFromHTML(html, parsedURL)
	if err != nil {
		outgoingLinks = nil
	}

	imageURLs, err := getImagesFromHTML(html, parsedURL)
	if err != nil {
		imageURLs = nil
	}

	return PageData{
		URL:             pageURL,
		H1:              h1,
		FirstParagraph:  firstParagraph,
		OutgoingLinks:   outgoingLinks,
		ImageURLs:     	 imageURLs,
	}
}