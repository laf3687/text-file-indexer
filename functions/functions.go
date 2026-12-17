package functions

import (
	"bufio"
	"indexsearcher/structures"
	"log"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"
)

func checkIfRuneIsLetter(c rune) bool {
	return unicode.IsLetter(c)
}

func bypassCharacters(r rune) bool {
	return (r == '\'' || r == '’' || r == '_')
	// return (r == '\'' || r == '.' || r == '’')
}

func doubleCheckBeforeAddingToTermMap(word []rune) string {
	upperBound := len(word)
	for i := len(word) - 1; i >= 0; i-- {
		if (bypassCharacters(word[i])) {
			upperBound = i
		} else {
			break
		}
	}
	return string(word[0:upperBound])
}

func addToTermMap(word []rune, index int, lineNumber int, termMap *map[string]structures.TermEntry) {
	key := doubleCheckBeforeAddingToTermMap(word)
	_, ok := (*termMap)[key]
	location := structures.Location{LineNumber: lineNumber, IndexInLine: index}
	if !ok {
		(*termMap)[key] = structures.TermEntry{
			Term:      key,
			Locations: []structures.Location{location},
			Count:     1,
		}
	} else {
		locationsSlice := (*termMap)[key].Locations
		oldCount := (*termMap)[key].Count
		(*termMap)[key] = structures.TermEntry{
			Term:      key,
			Locations: append(locationsSlice, location),
			Count:     oldCount + 1,
		}
	}
}

func tokenizeLine(line string, lineNumber int, termMap *map[string]structures.TermEntry) {
	startIndex := 0
	termCacheIndex := 0
	lineLength := len(line)
	termCache := make([]rune, lineLength)
	for index, char := range line {
		check := checkIfRuneIsLetter(char)
		if index+utf8.RuneLen(char)-1 == lineLength-1 && termCacheIndex != 0 {
			termCache[termCacheIndex] = char
			offset := 0
			if check {
				offset++ // offset if the last character is a valid character gets +1
			}
			word := termCache[0 : termCacheIndex+offset]
			addToTermMap(word, startIndex, lineNumber, termMap)
			break
		}

		// apostrophe checks
		if bypassCharacters(char) && termCacheIndex != 0 && index != lineLength-1 {
			runeLength := utf8.RuneLen(char)
			if index+runeLength != lineLength && checkIfRuneIsLetter(rune(line[index+runeLength])) {
				check = true
			}
		}

		if check {
			termCache[termCacheIndex] = char
			termCacheIndex++
		} else {
			if termCacheIndex != 0 {
				word := termCache[0:termCacheIndex]
				addToTermMap(word, startIndex, lineNumber, termMap)
				termCacheIndex = 0
			}
			startIndex = index + 1
		}
	}
}

func ParseFile(filename string) (map[string]structures.TermEntry, []string, error) {
	termMap := make(map[string]structures.TermEntry)
	lines := []string{}
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal("Could not open the file " + filename)
		return nil, nil, err
	}
	reader := bufio.NewScanner(file)
	lineNumber := 0
	for reader.Scan() {
		line := reader.Text()
		tokenizeLine(strings.ToLower(line), lineNumber, &termMap)
		lines = append(lines, line)
		lineNumber++
	}
	defer file.Close()
	if err := reader.Err(); err != nil {
		log.Fatal("Error while scanning file " + filename)
		return nil, nil, err
	}
	return termMap, lines, nil
}
