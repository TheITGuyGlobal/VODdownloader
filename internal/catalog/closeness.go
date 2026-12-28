package catalog

import (
	"sort"
	"strconv"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

// How close a title is to the search text, the closest first. These are the
// rules of MyTVPlayer (TITLE_CLOSENESS in Daos.kt).
const (
	matchWhole = iota // the whole title
	matchStart        // the start of the title
	matchWord         // the start of a later word
	matchOther        // all other matches, for example words in another order
)

// searchWords splits text into words in lower case. An apostrophe stays in
// its word.
func searchWords(s string) []string {
	words := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r == '\'' || r >= '0' && r <= '9' || r >= 'a' && r <= 'z' || r > 127)
	})
	out := words[:0]
	for _, w := range words {
		if w = strings.Trim(w, "'"); w != "" {
			out = append(out, w)
		}
	}
	return out
}

// fold removes accents, as the search index does, so that "amelie" is the
// same as "Amélie".
func fold(s string) string {
	for i := 0; i < len(s); i++ {
		if s[i] > 127 {
			return strings.Map(func(r rune) rune {
				if unicode.Is(unicode.Mn, r) {
					return -1
				}
				return r
			}, norm.NFD.String(s))
		}
	}
	return s
}

// closeness compares a title with the words of a search. The words must be
// in the title in the same order, with any text between them. A lower
// result is closer. Between two titles of the same step, the title with no
// other words between the search words is closer.
func closeness(title, words []string) int {
	t, phrase := strings.Join(title, " "), strings.Join(words, " ")
	if len(words) == 0 {
		return 2 * matchOther
	}
	if t == phrase {
		return 2 * matchWhole
	}
	step := matchOther
	first, last := words[0], words[len(words)-1]
	switch {
	case strings.HasPrefix(t, first) && len(words) > 1 && strings.HasSuffix(t, last) &&
		inOrder(strings.TrimSuffix(t, last), words[:len(words)-1]):
		step = matchWhole
	case strings.HasPrefix(t, first) && inOrder(t, words):
		step = matchStart
	case inOrder(" "+t, append([]string{" " + first}, words[1:]...)):
		step = matchWord
	}
	if step == matchOther {
		return 2 * matchOther
	}
	if step == matchStart && strings.HasPrefix(t, phrase) || step == matchWord && strings.Contains(t, " "+phrase) {
		return 2 * step
	}
	return 2*step + 1
}

func inOrder(t string, words []string) bool {
	for _, w := range words {
		i := strings.Index(t, w)
		if i < 0 {
			return false
		}
		t = t[i+len(w):]
	}
	return true
}

// sortByCloseness puts the closest titles first, and equal matches in the
// order of their titles.
func sortByCloseness(items []*Item, q string) {
	words := searchWords(fold(q))
	type ranked struct {
		it    *Item
		close int
		title string
	}
	rs := make([]ranked, len(items))
	for i, it := range items {
		title := searchWords(fold(it.Title))
		c := closeness(title, words)
		// The title has no year, but the search can: "inception 2010".
		if len(words) > 1 && it.Year > 0 && words[len(words)-1] == strconv.Itoa(it.Year) {
			c = min(c, closeness(append(title, strconv.Itoa(it.Year)), words))
		}
		rs[i] = ranked{it, c, strings.ToLower(it.Title)}
	}
	sort.SliceStable(rs, func(i, j int) bool {
		a, b := rs[i], rs[j]
		if a.close != b.close {
			return a.close < b.close
		}
		if a.title != b.title {
			return a.title < b.title
		}
		return a.it.Name < b.it.Name
	})
	for i, r := range rs {
		items[i] = r.it
	}
}
