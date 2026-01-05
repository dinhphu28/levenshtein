package main

import (
	"fmt"

	"dinhphu28/levenshtein/pkg"
)

func main() {
	// query word you want to test
	query := "hellenz"
	// query := "hell"

	// --- simulate SQL candidate results ---
	// in real system, this comes from:
	// SELECT headword FROM entries WHERE headword LIKE 'hell%'
	candidates := []string{
		"hell",
		"Hell's Canyon",
		"hell-bent",
		"hell-raiser",
		"hella",
		"hellacious",
		"Helladic",
		"Hellas",
		"hellbender",
		"hellcat",
		"hellebore",
		"helleborine",
		"Hellen",
		"Hellene",
		"Hellenic",
		"Hellenism",
		"Hellenistic",
		"Hellenize",
		"Hellenized",
		"heller",
		"Heller, Joseph",
		"Hellerwork",
		"Hellespont",
		"hellfire",
		"hellgrammite",
		"hellhole",
		"hellhound",
		"hellion",
		"hellish",
		"Hellman, Lillian",
		"hello",
		"Hells Angel",
		"hellscape",
		"helluva",
	}

	// compute ranked results
	results := pkg.RankByEditDistance(query, candidates)

	// limit output
	// topN := len(results)
	topN := min(len(results), 10)

	fmt.Printf("Query: %s\n", query)
	fmt.Println("Top matches:")

	for i := range topN {
		fmt.Printf("  %-10s  (distance=%d)\n", results[i].Word, results[i].Dist)
	}
}
