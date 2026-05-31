package analyzer

import (
	"strings"

	"golang.org/x/net/html"
)

func headerPresent(headers map[string]string, key string) bool {
	_, ok := headers[strings.ToLower(key)]
	return ok
}

func normalizeHeaders(h map[string][]string) map[string]string {
	out := make(map[string]string)
	for k, v := range h {
		if len(v) > 0 {
			out[strings.ToLower(k)] = v[0]
		}
	}
	return out
}

func walkHTML(n *html.Node, fn func(*html.Node)) {
	if n == nil {
		return
	}
	fn(n)
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkHTML(c, fn)
	}
}

func countTags(doc *html.Node, tag string) int {
	count := 0
	walkHTML(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == tag {
			count++
		}
	})
	return count
}

func getAttr(n *html.Node, key string) string {
	for _, a := range n.Attr {
		if a.Key == key {
			return a.Val
		}
	}
	return ""
}

func findMeta(doc *html.Node, name string) string {
	var value string
	walkHTML(doc, func(n *html.Node) {
		if n.Type != html.ElementNode || n.Data != "meta" {
			return
		}
		if getAttr(n, "name") == name || getAttr(n, "property") == name {
			value = getAttr(n, "content")
		}
	})
	return value
}

func findTitle(doc *html.Node) string {
	var title string
	walkHTML(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "title" && n.FirstChild != nil {
			title = n.FirstChild.Data
		}
	})
	return strings.TrimSpace(title)
}

func hasLangAttr(doc *html.Node) bool {
	found := false
	walkHTML(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "html" && getAttr(n, "lang") != "" {
			found = true
		}
	})
	return found
}

func countImagesWithoutAlt(doc *html.Node) (total, missing int) {
	walkHTML(doc, func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "img" {
			total++
			if getAttr(n, "alt") == "" {
				missing++
			}
		}
	})
	return total, missing
}

func hasViewportMeta(doc *html.Node) bool {
	return findMeta(doc, "viewport") != ""
}
