# primer-search

A cross-platform CLI tool for searching qPCR primer sequences from Origene, with automatic NCBI fallback.

Ported from the R `origene_primer_search()` function in the origene-primer project.

## Installation

```bash
git clone https://github.com/rainoffallingstar/primer-search.git
cd primer-search
go build -o primer-search .
```

Or download a pre-built binary from [GitHub Releases](https://github.com/rainoffallingstar/primer-search/releases).

**Prerequisites:** Chrome/Chromium browser must be installed (required by chromedp for headless browsing).

## Usage

```bash
# Search Origene for primer sequences
primer-search --gene ITGA9 --species Human

# Search with explicit NCBI fallback
primer-search --gene ITGA9 --use-ncbi

# Search with a specific NCBI gene ID
primer-search --gene ITGA9 --ncbi-id 3680

# Species support: Human or Mouse
primer-search --gene ITGA9 --species Mouse
```

### Flags

| Flag | Default | Description |
|------|---------|-------------|
| `--gene` | ITGA9 | Gene symbol |
| `--species` | Human | Species (Human or Mouse) |
| `--ncbi-id` | _(empty)_ | NCBI gene ID, skips NCBI gene search |
| `--use-ncbi` | false | Search NCBI instead of Origene |

### Output

- **stderr**: Human-readable progress messages
- **stdout**: Machine-readable results (primer sequences or transcript IDs, one per line)

### How it works

1. Searches Origene's qPCR primer database via headless Chrome
2. Parses the product detail page to extract Forward/Reverse primer sequences
3. If Origene returns no results, automatically falls back to NCBI:
   - Searches NCBI Gene database to find gene ID by species
   - Fetches NM_ transcript accessions from NCBI Datasets
   - Provides a link to NCBI Primer-BLAST for manual primer design

## License

MIT
