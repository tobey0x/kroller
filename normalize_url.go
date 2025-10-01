package main

import (
	"log"
	"net/url"
	"strings"
)

type NormalizedURL struct {
	Host   string
	Path   string
}

func normalizeURL(rawURL string) (string, error) {
	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		log.Fatal(err)
	}
	fullPath := parsedURL.Hostname() + parsedURL.Path
	fullPath = strings.ToLower(fullPath)

	fullPath = strings.TrimSuffix(fullPath, "/")
	return fullPath, nil
}
