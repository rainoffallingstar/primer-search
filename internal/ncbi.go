package internal

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/chromedp/chromedp"
)

const ncbiGeneBaseURL = "https://www.ncbi.nlm.nih.gov/gene"

var speciesLatinMap = map[string]string{
	"human": "Homo sapiens",
	"mouse": "Mus musculus",
}

func FullSpeciesName(species string) string {
	if name, ok := speciesLatinMap[strings.ToLower(species)]; ok {
		return name
	}
	return species
}

type NCBIGeneResult struct {
	GeneID  string
	Species string
}

func SearchGeneID(gene string) ([]NCBIGeneResult, error) {
	searchURL := fmt.Sprintf("%s/?term=%s", ncbiGeneBaseURL, gene)

	resp, err := http.Get(searchURL)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch NCBI gene page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("NCBI gene page returned status %d", resp.StatusCode)
	}

	doc, err := goquery.NewDocumentFromReader(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to parse NCBI gene page: %w", err)
	}

	var geneIDs []string
	doc.Find("span.gene-id").Each(func(i int, s *goquery.Selection) {
		id := strings.TrimSpace(s.Text())
		id = strings.TrimPrefix(id, "ID:")
		id = strings.TrimSpace(id)
		geneIDs = append(geneIDs, id)
	})

	var speciesList []string
	doc.Find("em").Each(func(i int, s *goquery.Selection) {
		speciesList = append(speciesList, strings.TrimSpace(s.Text()))
	})

	if len(speciesList) > len(geneIDs) {
		speciesList = speciesList[:len(geneIDs)]
	}

	var results []NCBIGeneResult
	for i, id := range geneIDs {
		species := ""
		if i < len(speciesList) {
			species = speciesList[i]
		}
		results = append(results, NCBIGeneResult{GeneID: id, Species: species})
	}

	if len(results) == 0 {
		return nil, fmt.Errorf("no gene results found on NCBI for %s", gene)
	}

	return results, nil
}

func MatchGeneID(results []NCBIGeneResult, fullSpecies string) string {
	for _, r := range results {
		if strings.EqualFold(r.Species, fullSpecies) {
			return r.GeneID
		}
	}
	return ""
}

func FetchTranscripts(ncbiID string) ([]string, error) {
	url := fmt.Sprintf("https://www.ncbi.nlm.nih.gov/datasets/gene/id/%s/products/", ncbiID)

	ctx, cancel := NewChromeContext(30 * time.Second)
	defer cancel()

	var html string
	err := chromedp.Run(ctx,
		chromedp.Navigate(url),
		chromedp.WaitVisible(`td`, chromedp.ByQuery),
		chromedp.OuterHTML("html", &html),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load NCBI datasets page with chromedp: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to parse NCBI datasets page: %w", err)
	}

	nmRE := regexp.MustCompile(`NM_\d+(?:\.\d+)?`)

	var transcripts []string
	seen := make(map[string]bool)
	doc.Find("td").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		if matches := nmRE.FindStringSubmatch(text); len(matches) > 0 {
			if !seen[matches[0]] {
				seen[matches[0]] = true
				transcripts = append(transcripts, matches[0])
			}
		}
	})

	if len(transcripts) == 0 {
		return nil, fmt.Errorf("no NM_ transcripts found on NCBI datasets page for gene ID %s", ncbiID)
	}

	return transcripts, nil
}
