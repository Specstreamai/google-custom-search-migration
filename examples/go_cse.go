// Google Custom Search JSON API client moved to SpecStream.
//
//	export SPECSTREAM_API_KEY=...
//	go run go_cse.go "kubernetes autoscaling best practices"
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"
)

// Before: const base = "https://www.googleapis.com/customsearch/v1"
const base = "https://api.specstream.ai/customsearch/v1"

type Item struct {
	Title       string `json:"title"`
	Link        string `json:"link"`
	Snippet     string `json:"snippet"`
	DisplayLink string `json:"displayLink"`
}

type Result struct {
	SearchInformation struct {
		TotalResults string `json:"totalResults"`
	} `json:"searchInformation"`
	Items []Item `json:"items"`
	Error *struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Status  string `json:"status"`
	} `json:"error"`
}

func search(client *http.Client, key, q string, start int) (*Result, error) {
	v := url.Values{}
	v.Set("q", q)
	v.Set("num", "10")
	v.Set("start", fmt.Sprint(start))
	req, err := http.NewRequest(http.MethodGet, base+"?"+v.Encode(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("X-Goog-Api-Key", key)
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var r Result
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return nil, err
	}
	if r.Error != nil {
		return nil, fmt.Errorf("%d %s: %s", r.Error.Code, r.Error.Status, r.Error.Message)
	}
	return &r, nil
}

func main() {
	key := os.Getenv("SPECSTREAM_API_KEY")
	if key == "" {
		fmt.Fprintln(os.Stderr, "Set SPECSTREAM_API_KEY (get one at https://specstream.ai/signup)")
		os.Exit(1)
	}
	q := strings.Join(os.Args[1:], " ")
	if q == "" {
		q = "best open source vector database 2026"
	}
	r, err := search(&http.Client{Timeout: 30 * time.Second}, key, q, 1)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("About %s results\n", r.SearchInformation.TotalResults)
	for i, it := range r.Items {
		fmt.Printf("%2d. %s\n    %s\n    %s\n\n", i+1, it.Title, it.Link, it.Snippet)
	}
}
