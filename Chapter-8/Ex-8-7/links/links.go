// Package links provides a link-extraction function.
package links

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/net/html"
)

// Extract makes an HTTP GET request to the specified URL, parses
// the response as HTML, and returns the links in the HTML document.
func ExtractAndCache(url string, cache bool) ([]string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("getting %s: %s", url, resp.Status)
	}
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body %s: %v", url, err)
	}
	defer resp.Body.Close()

	htmlStr := string(bodyBytes)

	if cache {
		err := cachePage(url, htmlStr, "html")
		if err != nil {
			log.Printf("error while caching: %v", err)
		}
	}

	doc, err := html.Parse(strings.NewReader(htmlStr))
	if err != nil {
		return nil, fmt.Errorf("parsing %s as HTML: %v", url, err)
	}
	var links []string
	visitNode := func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "a" {
			for _, a := range n.Attr {
				if a.Key != "href" {
					continue
				}
				link, err := resp.Request.URL.Parse(a.Val)
				if err != nil {
					continue // ignore bad URLs
				}
				links = append(links, link.String())
			}
		}
	}
	forEachNode(doc, visitNode, nil)
	return links, nil
}

func forEachNode(n *html.Node, pre func(n *html.Node), post func(n *html.Node)) {
	if pre != nil {
		pre(n)
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		forEachNode(c, pre, post)
	}
	if post != nil {
		post(n)
	}
}

func ExtractDomain(rawURL string) (string, error) {
	trimmed := strings.TrimSpace(rawURL)
	if trimmed == "" {
		return "", fmt.Errorf("empty URL")
	}
	if !strings.Contains(trimmed, "://") {
		trimmed = "https://" + trimmed
	}
	parsed, err := url.Parse(trimmed)
	if err != nil {
		return "", fmt.Errorf("invalid URL %s: %w", rawURL, err)
	}
	host := parsed.Hostname()
	if host == "" {
		return "", fmt.Errorf("no domain found in URL: %s", rawURL)
	}
	return strings.ToLower(host), nil
}

func cachePage(url, content, fileExtension string) error {
	domain, err := ExtractDomain(url)
	if err != nil {
		return fmt.Errorf("extracting domain %s: %v", url, err)
	}
	strSplit := strings.SplitN(url, domain, 2)
	if len(strSplit) != 2 {
		return fmt.Errorf("couldn't extract path after domain from url %s", url)
	}
	path := strSplit[1]
	path = URLPathToFilepath(path, true) + "." + fileExtension
	basePath := fmt.Sprintf("cache/%s", domain)
	fullPath := filepath.Join(basePath, path)

	dir := filepath.Dir(fullPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory %s: %v", dir, err)
	}
	err = os.WriteFile(fullPath, []byte(content), 0644)
	if err != nil {
		return fmt.Errorf("saving file %s: %v", fullPath, err)
	}

	return nil
}
func URLPathToFilepath(urlPath string, relative bool) string {
	cleaned := filepath.FromSlash(urlPath)
	if relative {
		cleaned = strings.TrimPrefix(cleaned, string(filepath.Separator))
	}
	return filepath.Clean(cleaned)
}
