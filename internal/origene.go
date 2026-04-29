package internal

import (
	"fmt"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

const origeneBaseURL = "https://www.origene.com.cn"

func SearchOrigene(gene, species string) ([]string, error) {
	searchURL := fmt.Sprintf(
		"%s/search?q=%s&species_filter=%s&model=&sub_category=qPCR+Primer+Pairs&fromPage=ivd",
		origeneBaseURL, gene, species,
	)

	ctx, cancel := NewChromeContext(30 * time.Second)
	defer cancel()

	var html string
	err := chromedp.Run(ctx,
		chromedp.Navigate(searchURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(8*time.Second),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load origene search page: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse origene search page: %w", err)
	}

	var links []string
	doc.Find("a.name").Each(func(i int, s *goquery.Selection) {
		if href, ok := s.Attr("href"); ok {
			links = append(links, href)
		}
	})

	return links, nil
}

func FetchPrimerSequences(detailURL string) (forward, reverse string, err error) {
	fullURL := origeneBaseURL + detailURL

	ctx, cancel := NewChromeContext(30 * time.Second)
	defer cancel()

	var html string
	err = chromedp.Run(ctx,
		chromedp.Navigate(fullURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(5*time.Second),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return "", "", fmt.Errorf("failed to load origene detail page: %w", err)
	}

	return parsePrimerSequences(html)
}

func SearchAndFetchPrimer(gene, species string) (forward, reverse string, err error) {
	searchURL := fmt.Sprintf(
		"%s/search?q=%s&species_filter=%s&model=&sub_category=qPCR+Primer+Pairs&fromPage=ivd",
		origeneBaseURL, gene, species,
	)

	ctx, cancel := NewChromeContext(60 * time.Second)
	defer cancel()

	var html string
	err = chromedp.Run(ctx,
		chromedp.Navigate(searchURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(8*time.Second),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return "", "", fmt.Errorf("failed to load origene search page: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", "", fmt.Errorf("failed to parse origene search page: %w", err)
	}

	var detailURL string
	doc.Find("a.name").Each(func(i int, s *goquery.Selection) {
		if detailURL == "" {
			if href, ok := s.Attr("href"); ok {
				detailURL = href
			}
		}
	})

	if detailURL == "" {
		return "", "", fmt.Errorf("no primer product found on origene for %s (%s)", gene, species)
	}

	fullDetailURL := origeneBaseURL + detailURL

	err = chromedp.Run(ctx,
		chromedp.Navigate(fullDetailURL),
		chromedp.WaitReady("body", chromedp.ByQuery),
		chromedp.Sleep(5*time.Second),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return "", "", fmt.Errorf("failed to load origene detail page: %w", err)
	}

	return parsePrimerSequences(html)
}

func parsePrimerSequences(html string) (forward, reverse string, err error) {
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return "", "", fmt.Errorf("failed to parse origene detail page: %w", err)
	}

	doc.Find("tr.attribute").Each(func(i int, s *goquery.Selection) {
		text := s.Text()
		if strings.Contains(text, "Forward Sequence") {
			forward = CleanSequence(text, "Forward Sequence")
		}
		if strings.Contains(text, "Reverse Sequence") {
			reverse = CleanSequence(text, "Reverse Sequence")
		}
	})

	if forward == "" && reverse == "" {
		return "", "", fmt.Errorf("primer sequences not found on detail page")
	}

	return forward, reverse, nil
}
