package memory

import (
	"strings"
	"unicode"
)

type Category string

const (
	CategoryInstructions Category = "Instructions"
	CategoryPreferences  Category = "Preferences"
	CategoryProjects     Category = "Projects"
	CategoryPersonal     Category = "Personal Context"
	CategoryGeneral      Category = "General"
)

type CategorizedEntry struct {
	Index    int
	Category Category
	Text     string
}

func Categorize(entry string) Category {
	s := strings.ToLower(strings.TrimSpace(entry))

	if s == "" {
		return CategoryGeneral
	}

	for _, prefix := range []string{
		"remember ", "always ", "never ",
		"don't ", "dont ", "stop ",
		"use ", "i want you to ",
	} {
		if strings.HasPrefix(s, prefix) {
			return CategoryInstructions
		}
	}

	for _, word := range []string{
		"i prefer", "i like", "i don't like",
		"dont like", "preferred", "language",
		"reply style", "response style", "tone",
	} {
		if strings.Contains(s, word) {
			return CategoryPreferences
		}
	}

	for _, word := range []string{
		"project", "repository", "repo",
		"codebase", "bot", "discord",
		"github", "website", "workspace",
		"nevinho", "application",
	} {
		if strings.Contains(s, word) {
			return CategoryProjects
		}
	}

	for _, word := range []string{
		"i am ", "i'm ", "my ", "i study",
		"student", "college", "bba",
		"career", "goal", "hobby", "study",
	} {
		if strings.Contains(s, word) {
			return CategoryPersonal
		}
	}

	return CategoryGeneral
}

func CategorizedEntries(configDir string) []CategorizedEntry {
	entries := Entries(configDir)
	result := make([]CategorizedEntry, 0, len(entries))

	for i, entry := range entries {
		result = append(result, CategorizedEntry{
			Index:    i + 1,
			Category: Categorize(entry),
			Text:     entry,
		})
	}

	return result
}

var retrievalStopWords = map[string]struct{}{
	"the": {}, "and": {}, "for": {}, "you": {}, "your": {},
	"are": {}, "with": {}, "this": {}, "that": {}, "from": {},
	"have": {}, "has": {}, "was": {}, "were": {}, "but": {},
	"can": {}, "will": {}, "would": {}, "could": {}, "should": {},
	"how": {}, "what": {}, "when": {}, "where": {}, "why": {},
	"who": {}, "which": {}, "does": {}, "did": {}, "not": {},
	"into": {}, "about": {}, "please": {}, "help": {}, "want": {},
	"need": {}, "just": {}, "then": {}, "than": {}, "also": {},
	"hai": {}, "ho": {}, "hoga": {}, "karo": {}, "karna": {},
	"mujhe": {}, "mera": {}, "meri": {}, "tum": {}, "aap": {},
}

func memoryTerms(text string) map[string]struct{} {
	terms := make(map[string]struct{})

	for _, term := range strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsDigit(r)
	}) {
		if len(term) < 3 {
			continue
		}
		if _, ignored := retrievalStopWords[term]; ignored {
			continue
		}
		terms[term] = struct{}{}
	}

	return terms
}

// RelevantEntries always includes instructions and preferences.
// Other memories are selected when they share meaningful words with the query.
func RelevantEntries(configDir, query string) []CategorizedEntry {
	entries := CategorizedEntries(configDir)
	queryTerms := memoryTerms(query)

	var result []CategorizedEntry

	for _, entry := range entries {
		if entry.Category == CategoryInstructions ||
			entry.Category == CategoryPreferences {
			result = append(result, entry)
			continue
		}

		entryTerms := memoryTerms(entry.Text)
		for term := range entryTerms {
			if _, found := queryTerms[term]; found {
				result = append(result, entry)
				break
			}
		}
	}

	return result
}
