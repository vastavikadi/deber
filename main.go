package main

import (
	"fmt"

	"github.com/vastavikadi/deber/crawler"
)

func main() {
	if domainName, err := crawler.HTMLExtractor("https://vastavikadi.space"); err != nil {
		fmt.Println(err)
	} else {
		fmt.Println("Domain name: ", domainName)
	}

	fmt.Println("====== VISITING THE SITE ======")

	if err := crawler.Crawler("https://vastavikadi.space"); err != nil {
		fmt.Println(err)
	}
}
