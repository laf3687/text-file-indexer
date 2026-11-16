package main

import (
	"bufio"
	"cmp"
	"fmt"
	"indexsearcher/functions"
	"indexsearcher/structures"
	"maps"
	"os"
	"runtime"
	"slices"
	"strings"
	"unicode/utf8"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Purple = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"
)

func displayTermEntry(te structures.TermEntry, lines *[]string, displayLocations bool) {
	fmt.Println(te.Term + " {")
	fmt.Println("  "+"Count: ", te.Count)
	if displayLocations {
		fmt.Println("  " + "Locations:")
		for _, location := range te.Locations {
			fmt.Print("    "+"Line: ", location.LineNumber+1)
			fmt.Println("  "+"Index: ", location.IndexInLine)
			// fmt.Println("    " + displayWhereThisWordIsInTheLine(te.Term, location, lines))
			paddedText, arrows := displayWhereThisWordIsInTheLine(te.Term, location, lines)
			fmt.Println("    " + paddedText)
			fmt.Println("    " + arrows)
		}
	}
	fmt.Println("}")
}

func displayMultiTermEntry(tes map[*structures.TermEntry]int, li int, lines *[]string, displayLocations bool) {
	terms := []string{}
	termEntries := make([]*structures.TermEntry, len(tes))
	for k := range tes {
		terms = append(terms, k.Term)
		termEntries = append(termEntries, k)
	}
	// terms = slices
	displayedTerms := strings.Join(terms, " AND ")

	fmt.Println(displayedTerms+" { found at line", li, "}")
}

func findRelevantTerms(query string, prefixMap *structures.PrefixMap) map[string]struct{} {
	return prefixMap.RetrieveTermsFromPrefix(query)
}

func displayRelevantTerms(query string, relevantTerms *map[string]struct{}, displayText bool) {
	filteredRelevantTerms := []string{}
	for key := range *relevantTerms {
		// len(key) - 4 <= len(query)
		if key != query && strings.Contains(key, query) {
			// fmt.Print(Yellow + key + Reset + " ")
			filteredRelevantTerms = append(filteredRelevantTerms, key)
		}
	}
	slices.SortFunc(filteredRelevantTerms, func(a string, b string) int {
		return cmp.Compare(a, b)
	})

	if displayText && len(filteredRelevantTerms) > 0 {
		fmt.Println(Blue + "Relevant Terms " + Reset)
	}
	for _, v := range filteredRelevantTerms {
		fmt.Print(Yellow + v + Reset + " ")
	}
	fmt.Println()
}

func displayWhereThisWordIsInTheLine(word string, location structures.Location, lines *[]string) (string, string) {
	padding := 20
	line := (*lines)[location.LineNumber]
	wordLength := utf8.RuneCountInString(word)
	minIndex := max(location.IndexInLine-padding, 0)
	maxIndex := min(location.IndexInLine+padding+wordLength, len(line))
	paddedText := line[minIndex:maxIndex]
	arrows := strings.Repeat(" ", utf8.RuneCountInString(line[minIndex:location.IndexInLine])) + strings.Repeat("^", wordLength)
	return paddedText, arrows
}

func displayNumberOfUniqueTerms(pfx structures.PrefixMap) int {
	n := 0
	for _, v := range pfx.Data {
		n += len(v)
	}
	return n
}

func printHeapUsage(label string) {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	fmt.Printf("[%s] Estimated Memory = %v KB\n", label, (m.Alloc / 768))
}

func findSingleTerm(text string, termMap *map[string]structures.TermEntry, prefixMap *structures.PrefixMap, lines *[]string, displayLocations bool) {
	terms := findRelevantTerms(text, prefixMap)
	v, ok := (*termMap)[text]
	if ok {
		displayTermEntry(v, lines, displayLocations)
		displayRelevantTerms(text, &terms, true)
	} else {
		fmt.Println(Red + "No entry found. Refine your search." + Reset)
		displayRelevantTerms(text, &terms, false)
	}
}

func findMultiTerm(query []string, termMap *map[string]structures.TermEntry, prefixMap *structures.PrefixMap, lines *[]string, displayLocations bool) {
	queryLength := len(query)
	wordLinesMap := make(map[int]map[*structures.TermEntry]int)
	for _, term := range query {
		termEntry, ok := (*termMap)[term]
		if ok {
			for _, lo := range termEntry.Locations {
				_, wlmOK := wordLinesMap[lo.LineNumber]
				if !wlmOK {
					wordLinesMap[lo.LineNumber] = map[*structures.TermEntry]int{}
				}
				wordLinesMap[lo.LineNumber][&termEntry] = wordLinesMap[lo.LineNumber][&termEntry] + 1
			}
		} else {
			fmt.Println(Red + term + " is not in the file." + Reset)
			return
		}
	}
	maps.DeleteFunc(wordLinesMap, func(i int, v map[*structures.TermEntry]int) bool {
		return queryLength != len(v)
	})

	if (len(wordLinesMap) == 0) {
		// placeholder
		fmt.Println("No results found.")
		return
	}
	linesSlice := slices.Collect(maps.Keys(wordLinesMap))
	slices.SortFunc(linesSlice, func(a int, b int) int { return a - b })
	for _, k := range linesSlice {
		displayMultiTermEntry(wordLinesMap[k], k, lines, displayLocations)
	}
	// for li, tes := range wordLinesMap {
	// 	displayMultiTermEntry(tes, li, lines, displayLocations)
	// }
	// fmt.Println(wordLinesMap)
}

func main() {
	if len(os.Args) == 1 {
		fmt.Println("Missing filename.")
		return
	}
	termMap, lines, err := functions.ParseFile(os.Args[1])
	if err != nil {
		return
	}
	prefixMap := structures.PrefixMap{}
	prefixMap.Init(termMap)

	fmt.Println(displayNumberOfUniqueTerms(prefixMap), "unique terms were indexed.")
	printHeapUsage("Memory")
	scanner := bufio.NewScanner(os.Stdin)
	fmt.Print("Enter word: ")
	for scanner.Scan() {
		text := scanner.Text()
		if text == "!exit" {
			return
		}
		displayLocations := false
		if strings.Contains(text, "/") {
			displayLocations = true
			text = strings.ReplaceAll(text, "/", "")
		}

		query := slices.DeleteFunc(strings.Split(text, " "), func(t string) bool { return t == "" || t == " " })
		if len(query) == 1 {
			findSingleTerm(query[0], &termMap, &prefixMap, &lines, displayLocations)
		} else if len(query) >= 1 {
			findMultiTerm(query, &termMap, &prefixMap, &lines, displayLocations)
		}

		fmt.Print("Enter word: ")
	}
	if err := scanner.Err(); err != nil {
		return
	}
}
