package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"primer-search/internal"
)

const primerBlastURL = "https://www.ncbi.nlm.nih.gov/tools/primer-blast/index.cgi?LINK_LOC=BlastHome"

func main() {
	gene := flag.String("gene", "ITGA9", "Gene symbol")
	species := flag.String("species", "Human", "Species (Human or Mouse)")
	ncbiID := flag.String("ncbi-id", "", "NCBI gene ID (optional, skips NCBI gene search)")
	useNCBI := flag.Bool("use-ncbi", false, "Search NCBI instead of Origene")
	flag.Parse()

	speciesLower := strings.ToLower(*species)
	if speciesLower != "human" && speciesLower != "mouse" {
		fmt.Fprintf(os.Stderr, "Unsupported species: %s. Please use Human or Mouse.\n", *species)
		os.Exit(1)
	}

	fullSpecies := internal.FullSpeciesName(*species)

	if *useNCBI || *ncbiID != "" {
		runNCBI(*gene, fullSpecies, *ncbiID)
		return
	}

	fmt.Fprintf(os.Stderr, "Searching gene %s in Origene ...\n", *gene)
	forward, reverse, err := internal.SearchAndFetchPrimer(*gene, *species)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Gene not found in Origene, trying NCBI ...\n")
		runNCBI(*gene, fullSpecies, *ncbiID)
		return
	}

	fmt.Fprintf(os.Stderr, "Forward sequence: %s\n", forward)
	fmt.Fprintf(os.Stderr, "Reverse sequence: %s\n", reverse)
	fmt.Fprintf(os.Stderr, "Validate the above sequences at %s\n", primerBlastURL)

	fmt.Printf("%s\n%s\n", forward, reverse)
}

func runNCBI(gene, fullSpecies, ncbiID string) {
	if ncbiID == "" {
		fmt.Fprintf(os.Stderr, "Searching NCBI for gene %s ...\n", gene)
		results, err := internal.SearchGeneID(gene)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}

		matchedID := internal.MatchGeneID(results, fullSpecies)
		if matchedID == "" {
			fmt.Fprintf(os.Stderr, "No matching NCBI gene ID found for %s (%s).\n", gene, fullSpecies)
			fmt.Fprintf(os.Stderr, "Available results:\n")
			for _, r := range results {
				fmt.Fprintf(os.Stderr, "  ID: %s, Species: %s\n", r.GeneID, r.Species)
			}
			os.Exit(1)
		}
		ncbiID = matchedID
	}

	fmt.Fprintf(os.Stderr, "Processing gene %s with NCBI ID: %s\n", gene, ncbiID)

	fmt.Fprintf(os.Stderr, "Launching headless Chrome to fetch transcript information...\n")
	transcripts, err := internal.FetchTranscripts(ncbiID)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error fetching transcripts: %v\n", err)
		os.Exit(1)
	}

	fmt.Fprintf(os.Stderr, "Detected transcripts: %s\n", strings.Join(transcripts, ", "))
	fmt.Fprintf(os.Stderr, "Further primer design at %s\n", primerBlastURL)

	fmt.Println(strings.Join(transcripts, "\n"))
}
