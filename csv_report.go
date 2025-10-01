package main

import (
	"encoding/csv"
	"os"
	"strings"
)

func writeCsvReport(pages map[string]PageData, filename string) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}

	writer := csv.NewWriter(file)

	headerRow := []string{
		"page_url",
		"h1",
		"first_paragraph",
		"outgoing_link_urls",
		"image_urls",
	}
	
	writer.Write(headerRow)

	for _, page := range pages {

		row := []string{
			page.Url,
			page.H1,
			page.FirstParagraph,
			strings.Join(page.Links, ";"),
			strings.Join(page.ImageUrls, ";"),
		}

		writer.Write(row)
	}

	csv.NewWriter(file)

	return nil
}