package crawler

import (
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
)

/*
Visits a link
Downloads the html of the site
saves to dir with domainName of the site
*/

func HTMLExtractor(link string) (string, error) {
	fmt.Println("Extracting HTML from link --> ", link)

	parsedUrl, err := url.Parse(link)
	if err != nil {
		return "", fmt.Errorf("Failed to PARSE link: %v", err)
	}

	domainName := strings.Split(parsedUrl.Host, ".")

	http.DefaultTransport.(*http.Transport).TLSClientConfig = &tls.Config{InsecureSkipVerify: false}

	resp, err := http.Get(link)
	if err != nil {
		return "", fmt.Errorf("Failed to GET html: %v", err)
	}

	defer resp.Body.Close()

	htmlData, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("Failed to READ html: %v", err)
	}

	dirPath := fmt.Sprintf("./htmlRecords/%s", domainName[0])

	errDir := os.Mkdir(dirPath, os.FileMode(os.O_CREATE)|os.FileMode(os.O_RDWR))
	if errDir != nil {
		return "", fmt.Errorf("Failed to MAKE project dir: %v", err)
	}

	f, err := os.OpenFile(dirPath+"/index.html", os.O_RDWR|os.O_CREATE, 0777)
	if err != nil {
		return "", fmt.Errorf("Failed to OPEN file: %v", err)
	}

	defer f.Close()

	_, errW := f.Write(htmlData)
	if errW != nil {
		return "", fmt.Errorf("Failed to WRITE html content: %v", err)
	}

	return domainName[0], nil
}
