package catalog

import (
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/biskyt/voddownloader/internal/naming"
	"github.com/biskyt/voddownloader/internal/provider"
	"github.com/biskyt/voddownloader/internal/store"
)

func TestSearchOrder(t *testing.T) {
	if err := naming.SetPrefixPattern(store.DefaultStripPrefixExpr); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = naming.SetPrefixPattern("") })
	st, err := store.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	p := &store.Provider{Name: "a", Type: "m3u", URL: "x"}
	if err := st.SaveProvider(p); err != nil {
		t.Fatal(err)
	}
	var items []provider.Item
	// The closest match is not first in the order of the provider.
	for i, n := range []string{
		"EN - Agents of NCIS", "EN - NCIS: Sydney (2023)", "EN - NCIS New Orleans", "EN - NCIS (2003)", "DE - NCIS (2003)",
		"The Batman (2022)", "Batman (1989)", "Batman Begins (2005)",
		"The Big Matrix", "The Matrix Reloaded", "Enter the Matrix", "The Matrix", "Matrix of the Dead",
		"Amelie Rising", "Amélie (2001)",
		"Inception: The Making Of (2010)", "Inception (2010)",
		"Rob and Romesh Vs", "Spider-Man", "Spider-Man 2",
	} {
		items = append(items, provider.Item{Kind: "movie", RemoteID: strconv.Itoa(i), Name: n, CategoryID: "1", Added: int64(i)})
	}
	s := New(st)
	if err := s.save(p.ID, nil, items, nil); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ q, sort, want string }{
		{"ncis", "", "DE - NCIS (2003)|EN - NCIS (2003)|EN - NCIS New Orleans|EN - NCIS: Sydney (2023)|EN - Agents of NCIS"},
		{"batman", "match", "Batman (1989)|Batman Begins (2005)|The Batman (2022)"},
		{"the matrix", "", "The Matrix|The Big Matrix|The Matrix Reloaded|Enter the Matrix|Matrix of the Dead"},
		{"amelie", "", "Amélie (2001)|Amelie Rising"},
		{"inception 2010", "", "Inception (2010)|Inception: The Making Of (2010)"},
		{"rob romesh", "", "Rob and Romesh Vs"},
		{"spider man", "", "Spider-Man|Spider-Man 2"},
		{"batman", "name", "Batman (1989)|Batman Begins (2005)|The Batman (2022)"},
		{"ncis", "name", "EN - Agents of NCIS|DE - NCIS (2003)|EN - NCIS (2003)|EN - NCIS New Orleans|EN - NCIS: Sydney (2023)"},
		{"batman", "added", "Batman Begins (2005)|Batman (1989)|The Batman (2022)"},
	} {
		r, err := s.Search(p.ID, c.q, c.sort)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, it := range r.Movies {
			got = append(got, it.Name)
		}
		if g := strings.Join(got, "|"); g != c.want {
			t.Errorf("%q sorted by %q:\n got %s\nwant %s", c.q, c.sort, g, c.want)
		}
	}
}
