package main

import (
	"fmt"
	"sort"
	"strings"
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
	results := rankByEditDistance(query, candidates)

	// limit output
	topN := 10
	if len(results) < topN {
		topN = len(results)
	}

	fmt.Printf("Query: %s\n", query)
	fmt.Println("Top matches:")

	for i := 0; i < topN; i++ {
		fmt.Printf("  %-10s  (distance=%d)\n", results[i].word, results[i].dist)
	}
}

// ------------------------------------------
// ranking logic
// ------------------------------------------

type match struct {
	word string
	dist int
}

func rankByEditDistance(query string, candidates []string) []match {
	q := strings.ToLower(query)

	var list []match
	for _, c := range candidates {
		d := levenshtein(q, strings.ToLower(c))
		list = append(list, match{word: c, dist: d})
	}

	sort.Slice(list, func(i, j int) bool {
		if list[i].dist == list[j].dist {
			return list[i].word < list[j].word
		}
		return list[i].dist < list[j].dist
	})

	return list
}

// ------------------------------------------
// Unicode-safe Levenshtein distance
// ------------------------------------------

func levenshtein(a, b string) int {
	ar := []rune(a)
	br := []rune(b)

	da := make([][]int, len(ar)+1)
	for i := range da {
		da[i] = make([]int, len(br)+1)
	}

	for i := 0; i <= len(ar); i++ {
		da[i][0] = i
	}
	for j := 0; j <= len(br); j++ {
		da[0][j] = j
	}

	for i := 1; i <= len(ar); i++ {
		for j := 1; j <= len(br); j++ {
			cost := 0
			if ar[i-1] != br[j-1] {
				cost = 1
			}

			da[i][j] = min3(
				da[i-1][j]+1,      // deletion
				da[i][j-1]+1,      // insertion
				da[i-1][j-1]+cost, // substitution
			)
		}
	}
	return da[len(ar)][len(br)]
}

func min3(a, b, c int) int {
	if a <= b && a <= c {
		return a
	}
	if b <= c {
		return b
	}
	return c
}
