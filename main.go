package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"net/http"
)

type result struct {
	status string
	header http.Header
	body   []byte
	err    error
}

func ParseArgs() (int, []string) {
	var timeout int
	flag.IntVar(&timeout, "t", 15, "timeout in second")
	flag.IntVar(&timeout, "timeout", 15, "timeout in second")

	flag.Parse()

	urls := flag.Args()

	return timeout, urls
}

func doRequest(ctx context.Context, url string) result {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return result{err: err}
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return result{err: err}
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return result{err: err}
	}

	return result{
		status: resp.Status,
		header: resp.Header,
		body:   body,
	}
}

func main() {
	timeout, urls := ParseArgs()

	fmt.Println(urls)
	fmt.Println(timeout)

	ctx := context.Background()
	res := doRequest(ctx, urls[0])
	if res.err != nil {
		fmt.Println("request error:", res.err)
		return
	}

	fmt.Println(res.status)

	for key, values := range res.header {
		for _, value := range values {
			fmt.Printf("%s: %s\n", key, value)
		}
	}

	fmt.Println(string(res.body))
}
