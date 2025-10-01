package main

import (
	"fmt"
	"log"
	"os"
)

func Hello(name string) string {
	message := fmt.Sprintf("Hi, %v. Welcome!", name)
	return message
}

func main() {
	fmt.Println(Hello("Tobi"))
	fmt.Println("Hello, World!")

	if len(os.Args) < 2 {
		fmt.Println("no website provided")
		os.Exit(1)
	}
	if len(os.Args) > 2 {
		fmt.Println("too many arguments provided")
		os.Exit(1)
	}
	baseURL := os.Args[1]
	// normalizedBaseURL, err := normalizeURL(baseURL)
	// if err != nil {
	// 	fmt.Printf("couldn't normalize base URL %q: %v", baseURL, err)
	// 	os.Exit(1)
	// }
	fmt.Println(baseURL)

	// result, err := getHTML(baseURL)
	// if err != nil {
	// 	fmt.Printf("couldn't get HTML: %v", err)
	// 	os.Exit(1)
	// }
	// log.Printf("%s",result)

	pages := make(map[string]int)
	crawlPage(baseURL, baseURL, pages)
	fmt.Println("Crawled pages and their counts:")
	
	for k, v := range pages {
		fmt.Printf("%s: %d\n", k, v)
	}
	log.Printf("Results: %v", pages)
	
}