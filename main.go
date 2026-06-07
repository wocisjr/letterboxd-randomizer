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
	// Inicializace Colly scraperu
	c := colly.NewCollector(
		colly.AllowedDomains("letterboxd.com"),
	)

	// Do tohoto pole budeme ukládat nalezené filmy
	var watchlist []string

	// CSS selektor pro film v seznamu na Letterboxd
	// Letterboxd používá divy s třídou .poster-container, kde uvnitř je img s alt textem (název filmu)
	c.OnHTML("img.image", func(e *colly.HTMLElement) {
		movieTitle := e.Attr("alt") // Alt text obrázku obsahuje název filmu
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

	// Logger pro sledování chyb nebo úspěšného požadavku
	c.OnRequest(func(r *colly.Request) {
		fmt.Printf("Visiting: %s\n", r.URL.String())
	})

	// Spuštění scraperu pro konkrétního uživatele
	var username string

	fmt.Print("Write your letterboxd username:")
	fmt.Scanln(&username)
	url := fmt.Sprintf("https://letterboxd.com/%s/watchlist/", username)

	err := c.Visit(url)
	if err != nil {
		log.Fatalf("Error when scraping: %v", err)
	}

	// --- Randomizace ---
	if len(watchlist) == 0 {
		fmt.Println("The watchlist is empty.")
		return
	}

	fmt.Printf("\nSuccessfully loaded %d films.\n", len(watchlist))

	// Inicializace generátoru náhodných čísel
	r := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Výběr náhodného indexu z pole
	randomIndex := r.Intn(len(watchlist))
	randomMovie := watchlist[randomIndex]

	fmt.Printf("Watch: %s", randomMovie)
}
