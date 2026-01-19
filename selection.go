package scour

import (
	"net/url"

	"golang.org/x/net/html"
	"github.com/PuerkitoBio/goquery"
)

// Link is used for holding link data
type Link struct {
	node   *html.Node
	method string
	url    *url.URL
}

func (l *Link) Method() string {
	return l.method
}

// Create the new path for Link
func (l *Link) Url() string {
	var href string
	for _, attr := range l.node.Attr {
		if attr.Key == "href" {
			href = attr.Val
			break
		}
	}

	relative, err := url.Parse(href)
	if err != nil {
		return ""
	}

	return l.url.ResolveReference(relative).String()
}

// Selection embeds goquery's Selection object
// to provide a current URL
type Selection struct {
	*goquery.Selection

	// make this better?
	current *url.URL
}
