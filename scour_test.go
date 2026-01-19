package scour

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestLinkUrlBrittle(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><body><a class='foo' href='/about'>About</a></body></html>")
	}))
	defer ts.Close()

	client := NewClient()
	crawler, err := client.Request("GET", ts.URL)
	if err != nil {
		t.Fatal(err)
	}

	link, err := crawler.SelectLink("About")
	if err != nil {
		t.Fatal(err)
	}

	url := link.Url()
	expected := ts.URL + "/about"
	if url != expected {
		t.Errorf("Expected %s, got %s", expected, url)
	}
}

func TestLinkUrlAbsolute(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><body><a href='http://google.com'>Google</a></body></html>")
	}))
	defer ts.Close()

	client := NewClient()
	crawler, _ := client.Request("GET", ts.URL)
	link, _ := crawler.SelectLink("Google")

	url := link.Url()
	expected := "http://google.com"
	if url != expected {
		t.Errorf("Expected %s, got %s", expected, url)
	}
}

func TestLinkUrlRelativePath(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "<html><body><a href='about'>About</a></body></html>")
	}))
	defer ts.Close()

	client := NewClient()
	crawler, _ := client.Request("GET", ts.URL+"/path/")
	link, _ := crawler.SelectLink("About")

	url := link.Url()
	expected := ts.URL + "/path/about"
	if url != expected {
		t.Errorf("Expected %s, got %s", expected, url)
	}
}

func TestClickRelative(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/about" {
			fmt.Fprintln(w, "Welcome to About Page")
		} else {
			fmt.Fprintln(w, "<html><body><a href='/about'>About</a></body></html>")
		}
	}))
	defer ts.Close()

	client := NewClient()
	crawler, _ := client.Request("GET", ts.URL)
	link, _ := crawler.SelectLink("About")
	crawler, err := client.Click(link)
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(crawler.Find("body").Text(), "Welcome to About Page") {
		t.Errorf("Expected 'Welcome to About Page', got '%s'", crawler.Find("body").Text())
	}
}
