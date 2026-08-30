package main

import (
	"flag"
	"fmt"
)

func ParseArgs() (int, []string) {
	var timeout int
	flag.IntVar(&timeout, "t", 15, "timeout in second")
	flag.IntVar(&timeout, "timeout", 15, "timeout in second")

	flag.Parse()

	urls := flag.Args()

	return timeout, urls
}

func main() {
	timeout, urls := ParseArgs()

	fmt.Println(urls)
	fmt.Println(timeout)
}
