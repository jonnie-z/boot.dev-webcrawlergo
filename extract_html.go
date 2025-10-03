package main

import (
	"log"
	"net/url"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

func getH1FromHtml(html string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", err
	}

	h1Text := doc.Find("h1").First().Text()

	return h1Text, nil
}

func getFirstPFromHtml(html string) (string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", err
	}

	pText := doc.Find("p").First().Text()

	return pText, nil
}

func getUrlsFromHtml(htmlBody string, baseUrl *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	anchorTags := make([]string, 0)
	doc.Find("a").Each(func(index int, selection *goquery.Selection) {
		href, exists := selection.Attr("href")
		if exists {
			containsHttps := strings.Contains(href, "https")
			if !containsHttps {
				href = baseUrl.Scheme + "://" + baseUrl.Host + href
			}

			anchorTags = append(anchorTags, href)
		}
	})

	return anchorTags, nil
}

func getImagesFromHtml(htmlBody string, baseUrl *url.URL) ([]string, error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlBody))
	if err != nil {
		return nil, err
	}

	anchorTags := make([]string, 0)
	doc.Find("img").Each(func(index int, selection *goquery.Selection) {
		href, exists := selection.Attr("src")
		if exists {
			containsHttps := strings.Contains(href, "https")
			if !containsHttps {
				href = baseUrl.Scheme + "://" + baseUrl.Host + href
			}

			anchorTags = append(anchorTags, href)
		}
	})

	return anchorTags, nil
}

type PageData struct {
	Url            string
	H1             string
	FirstParagraph string
	Links          []string
	ImageUrls      []string
}

func extractPageData(html, pageUrl string) PageData {
	baseUrl, err := url.Parse(pageUrl)
	if err != nil {
		log.Fatalf("unexpected err: %v", err)
	}

	h1, err := getH1FromHtml(html)
	if err != nil {
		log.Fatalf("unexpected err: %v", err)
	}

	firstParagraph, err := getFirstPFromHtml(html)
	if err != nil {
		log.Fatalf("unexpected err: %v", err)
	}

	links, err := getUrlsFromHtml(html, baseUrl)
	if err != nil {
		log.Fatalf("unexpected err: %v", err)
	}

	imageUrls, err := getImagesFromHtml(html, baseUrl)
	if err != nil {
		log.Fatalf("unexpected err: %v", err)
	}

	return PageData{
		Url:            pageUrl,
		H1:             h1,
		FirstParagraph: firstParagraph,
		Links:          links,
		ImageUrls:      imageUrls,
	}
}
