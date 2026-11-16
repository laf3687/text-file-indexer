package structures

var ASCII_LOWERCASE_LOWER_BOUND = 97  // a
var ASCII_LOWERCASE_UPPER_BOUND = 122 // z

type Location struct {
	LineNumber  int
	IndexInLine int
}

type TermEntry struct {
	Term      string
	Locations []Location
	Count     int
}

type PrefixMap struct {
	Data map[rune]map[string]struct{}
}

func (pm *PrefixMap) Init(terms map[string]TermEntry) {
	pm.Data = make(map[rune]map[string]struct{})
	for i := ASCII_LOWERCASE_LOWER_BOUND; i <= ASCII_LOWERCASE_UPPER_BOUND; i++ {
		pm.Data[rune(i)] = make(map[string]struct{})
	}
	for term := range terms {
		firstLetter := rune(term[0])
		// pm.Data[firstLetter] = append(pm.Data[firstLetter], term)
		firstLetterMapping, ok := pm.Data[firstLetter]
		if (ok) {
			firstLetterMapping[term] = struct{}{}
		}
	}
}

func (pm *PrefixMap) RetrieveTermsFromPrefix(query string) map[string]struct{} {
	data := make(map[string]struct{})
	if query == "" {
		return data
	}
	v, ok := pm.Data[rune(query[0])]
	if len(query) == 0 || !ok {
		return data
	}
	return v
}