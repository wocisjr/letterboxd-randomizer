package main

import (
	"fmt"
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/gocolly/colly/v2"
)

func main() {

	c := colly.NewCollector(
		colly.AllowedDomains("letterboxd.com"),
	)

	var watchlist []string

	c.OnHTML("img.image", func(e *colly.HTMLElement) {
		movieTitle := e.Attr("alt")
		if movieTitle != "" {
			watchlist = append(watchlist, movieTitle)
		}
	})

	c.OnHTML("a", func(e *colly.HTMLElement) {
		if strings.TrimSpace(e.Text) == "Older" {
			nextURL := e.Request.AbsoluteURL(e.Attr("href"))
			if nextURL != "" {
				_ = e.Request.Visit(nextURL)
			}
		}
	})

	c.OnRequest(func(r *colly.Request) {
		fmt.Printf("Visiting: %s\n", r.URL.String())
	})

	var username string

	fmt.Print("Write your letterboxd username:")
	fmt.Scanln(&username)
	url := fmt.Sprintf("https://letterboxd.com/%s/watchlist/", username)

	err := c.Visit(url)
	if err != nil {
		log.Fatalf("Error when scraping: %v", err)
	}

	if len(watchlist) == 0 {
		fmt.Println("The watchlist is empty.")
		return
	}

	fmt.Printf("\nSuccessfully loaded %d films.\n", len(watchlist))

	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	randomIndex := r.Intn(len(watchlist))
	randomMovie := watchlist[randomIndex]

	fmt.Printf("Watch: %s", randomMovie)
}
