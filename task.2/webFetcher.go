package task2

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"sync"
	"time"
)

func WebFetcher() {
	urls := []string{
        "https://pokeapi.co/api/v2/pokemon?offset=1&limit=1",
        "https://pokeapi.co/api/v2/pokemon?offset=2&limit=1",
        "https://pokeapi.co/api/v2/pokemon?offset=3&limit=1",
        "https://pokeapi.co/api/v2/pokemon?offset=4&limit=1",
        "https://pokeapi.co/api/v2/pokemon?offset=5&limit=1",
	}

	results := make(chan string)
	var wg sync.WaitGroup

	go func() {
		for res := range results{
			log.Println(res)
		}
	}()

	for _, url := range urls{
		wg.Add(1)
		go fetchURL(url, results, &wg)
	}

	wg.Wait()
	close(results)

	log.Println(results)
}

func fetchURL(url string, ch chan<- string, wg *sync.WaitGroup){
	defer wg.Done()

	client := http.Client{Timeout: 5 * time.Second}

	resp, err := client.Get(url)
	if err != nil {
		ch <- fmt.Sprintf("ERROR fetching %s : %v", url, err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ch <- fmt.Sprintf("ERROR fetching %s : %v", url, err)
	return
	}
	type PokemonResponse struct{
		Results []struct{
			Name string
			URL string
		}
	}

	var data PokemonResponse
	if err := json.Unmarshal(body, &data); err != nil {
		ch <- fmt.Sprintf("ERROR parsing JSON %s : %v", url, err)
		return
	}

	// results
	for _, p := range data.Results{
		ch <- fmt.Sprintf("Name: %s | URL: %s", p.Name, p.URL)
	}

}