package main

import (
	"net/url"
	"reflect"
	"testing"
)

func TestExtractH1(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name:     "one h1",
			html:     "<body><h1>wow</h1></body>",
			expected: "wow",
		},
		{
			name:     "h1 with p",
			html:     "<body><h1>wow wow whee wow</h1><p>wheeee</p></body>",
			expected: "wow wow whee wow",
		},
		{
			name:     "no h1",
			html:     "<body><p>wheeee</p></body>",
			expected: "",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getH1FromHtml(tc.html)
			if err != nil {
				t.Errorf("\nTest %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("\nTest %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestExtractP(t *testing.T) {
	tests := []struct {
		name     string
		html     string
		expected string
	}{
		{
			name:     "no p",
			html:     "<body><h1>wow</h1></body>",
			expected: "",
		},
		{
			name:     "p with h1",
			html:     "<body><h1>wow wow whee wow</h1><p>wheeee</p></body>",
			expected: "wheeee",
		},
		{
			name:     "just p",
			html:     "<body><p>wheeee</p></body>",
			expected: "wheeee",
		},
		{
			name:     "multiple p",
			html:     "<body><p>wooooo</p><p>wheeee</p></body>",
			expected: "wooooo",
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual, err := getFirstPFromHtml(tc.html)
			if err != nil {
				t.Errorf("\nTest %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}
			if actual != tc.expected {
				t.Errorf("\nTest %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestExtractURLs(t *testing.T) {
	tests := []struct {
		name      string
		inputUrl  string
		inputBody string
		expected  []string
	}{
		{
			name:      "bootdev blog",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body><a href="https://blog.boot.dev"><span>Boot.dev</span></a></body></html>`,
			expected:  []string{"https://blog.boot.dev"},
		},
		{
			name:      "bootdev blog boo",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body><a href="https://blog.boot.dev/boo"><span>Boot.dev</span></a></body></html>`,
			expected:  []string{"https://blog.boot.dev/boo"},
		},
		{
			name:      "bootdev blog boo relative",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body><a href="/boo"><span>Boot.dev</span></a></body></html>`,
			expected:  []string{"https://blog.boot.dev/boo"},
		},
		{
			name:      "no links",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body></body></html>`,
			expected:  []string{},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseUrl, err := url.Parse(tc.inputUrl)
			if err != nil {
				t.Errorf("\nTest %v - '%s' FAIL: couldn't parse input URL: %v", i, tc.name, err)
				return
			}

			actual, err := getUrlsFromHtml(tc.inputBody, baseUrl)
			if err != nil {
				t.Errorf("\nTest %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("\nTest %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}

func TestExtractImages(t *testing.T) {
	tests := []struct {
		name      string
		inputUrl  string
		inputBody string
		expected  []string
	}{
		{
			name:      "logo img url",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body><img src="/logo.png" alt="Logo"></body></html>`,
			expected:  []string{"https://blog.boot.dev/logo.png"},
		},
		{
			name:      "logo img url absolute",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body><img src="https://blog.boot.dev/logo.png" alt="Logo"></body></html>`,
			expected:  []string{"https://blog.boot.dev/logo.png"},
		},
		{
			name:      "no img",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body></body></html>`,
			expected:  []string{},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			baseUrl, err := url.Parse(tc.inputUrl)
			if err != nil {
				t.Errorf("\nTest %v - '%s' FAIL: couldn't parse input URL: %v", i, tc.name, err)
				return
			}

			actual, err := getImagesFromHtml(tc.inputBody, baseUrl)
			if err != nil {
				t.Errorf("\nTest %v - '%s' FAIL: unexpected error: %v", i, tc.name, err)
				return
			}

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("\nTest %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
func TestExtractPageData(t *testing.T) {
	tests := []struct {
		name      string
		inputUrl  string
		inputBody string
		expected  PageData
	}{
		{
			name:      "logo img url",
			inputUrl:  "https://blog.boot.dev",
			inputBody: `<html><body><h1>Test Title</h1><p>This is the first paragraph.</p><a href="/link1">Link 1</a><img src="/image1.jpg" alt="Image 1"></body></html>`,
			expected: PageData{
				Url:            "https://blog.boot.dev",
				H1:             "Test Title",
				FirstParagraph: "This is the first paragraph.",
				Links:          []string{"https://blog.boot.dev/link1"},
				ImageUrls:      []string{"https://blog.boot.dev/image1.jpg"},
			},
		},
	}

	for i, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			actual := extractPageData(tc.inputBody, tc.inputUrl)

			if !reflect.DeepEqual(actual, tc.expected) {
				t.Errorf("\nTest %v - %s FAIL: expected URL: %v, actual: %v", i, tc.name, tc.expected, actual)
			}
		})
	}
}
