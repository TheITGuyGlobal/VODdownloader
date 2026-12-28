package catalog

import (
	"fmt"
	"path/filepath"
	"testing"

	"github.com/biskyt/voddownloader/internal/provider"
	"github.com/biskyt/voddownloader/internal/store"
)

func TestSaveKeepsSearchIndexCorrect(t *testing.T) {
	st, err := store.Open(filepath.Join(t.TempDir(), "db.sqlite"))
	if err != nil {
		t.Fatal(err)
	}
	defer st.Close()
	s := New(st)
	var pids []int64
	for _, name := range []string{"a", "b"} {
		p := &store.Provider{Name: name, Type: "m3u", URL: "x"}
		if err := st.SaveProvider(p); err != nil {
			t.Fatal(err)
		}
		pids = append(pids, p.ID)
	}
	items := func(word string, n int) []provider.Item {
		var out []provider.Item
		for i := 0; i < n; i++ {
			// 601 rows: more than two full insert batches and one part batch.
			out = append(out, provider.Item{Kind: "movie", RemoteID: fmt.Sprint(i), Name: fmt.Sprintf("%s film %d", word, i), CategoryID: "1"})
		}
		return append(out, provider.Item{Kind: "series", RemoteID: "s1", Name: word + " show", CategoryID: "9"})
	}
	cats := []provider.Category{{ID: "1", Name: "Films", Kind: "movie"}}

	if err := s.save(pids[0], cats, items("alpha", 600), nil); err != nil {
		t.Fatal(err)
	}
	// A second refresh replaces the first catalogue. SQLite gives the new
	// rows the same row IDs, so a stale index entry gives wrong results.
	if err := s.save(pids[0], cats, items("beta", 600), nil); err != nil {
		t.Fatal(err)
	}
	if err := s.save(pids[1], cats, items("gamma", 10), nil); err != nil {
		t.Fatal(err)
	}

	check := func(pid int64, q string, movies, series int) {
		t.Helper()
		r, err := s.Search(pid, q, "")
		if err != nil {
			t.Fatal(err)
		}
		if len(r.Movies) != movies || len(r.Series) != series {
			t.Errorf("search %q in provider %d: %d movies, %d series; want %d, %d", q, pid, len(r.Movies), len(r.Series), movies, series)
		}
	}
	check(pids[0], "alpha", 0, 0)
	check(pids[0], "beta", 600, 1)
	check(pids[1], "gamma", 10, 1)
	check(pids[0], "gamma", 0, 0)

	// The category of the series was not listed, so it goes in a new one.
	cs, err := s.Categories(pids[0], "series")
	if err != nil || len(cs) != 1 || cs[0].Count != 1 {
		t.Errorf("series categories = %+v, %v", cs, err)
	}
	if _, err := st.DB.Exec(`INSERT INTO items_fts(items_fts, rank) VALUES('integrity-check', 1)`); err != nil {
		t.Errorf("search index integrity: %v", err)
	}

	// Delete a provider: its rows leave the index, the other provider stays.
	if err := st.DeleteProvider(pids[0]); err != nil {
		t.Fatal(err)
	}
	check(pids[1], "gamma", 10, 1)
	if _, err := st.DB.Exec(`INSERT INTO items_fts(items_fts, rank) VALUES('integrity-check', 1)`); err != nil {
		t.Errorf("search index integrity after delete: %v", err)
	}
}
