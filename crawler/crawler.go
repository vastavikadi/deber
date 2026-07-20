package crawler

import (
	"fmt"

	"github.com/gocolly/colly/v2"
)
 
type metadata struct {
	title string
	description string
}

func Crawler(link string) error {
	c := colly.NewCollector()

	var mtd metadata

	c.OnHTML("title", func(e *colly.HTMLElement){
		fmt.Printf("%+v", e)
		mtd.title = e.Text
		fmt.Println("=========")
		fmt.Printf("%+v", mtd)
	})
	c.OnHTML("meta[name='description']", func(e *colly.HTMLElement){
		fmt.Printf("%+v", e)
		mtd.description = e.Attr("content")
		fmt.Println("=========")
		fmt.Printf("%+v", mtd)
	})

	if err := c.Visit(link); err != nil {
		return fmt.Errorf("error visiting the site: %v", err)
	}

	return nil
}
