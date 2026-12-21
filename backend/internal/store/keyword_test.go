package store

import (
	"path/filepath"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	st, err := Open(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return st
}

func TestKeywordSetRoundTrip(t *testing.T) {
	st := openTestStore(t)
	p := &Product{Name: "p", BusinessModel: "Affiliate"}
	if err := st.CreateProduct(p); err != nil {
		t.Fatal(err)
	}
	ok, count := st.HasVerifiedKeywords(p.ID)
	if ok || count != 0 {
		t.Fatalf("empty product reports verified keywords: %v/%d", ok, count)
	}
	keywords := []Keyword{
		{Keyword: "automatic cat litter box", Volume: 60000, CPC: 2.5, KD: 20, Source: "export", Confidence: 1},
		{Keyword: "self cleaning litter box", Volume: 12000, Source: "export", Confidence: 1},
	}
	if err := st.SaveKeywordSet(p.ID, "seed", keywords); err != nil {
		t.Fatal(err)
	}
	ok, count = st.HasVerifiedKeywords(p.ID)
	if !ok || count != 2 {
		t.Fatalf("HasVerifiedKeywords = %v/%d, want true/2", ok, count)
	}
	sets, err := st.ListKeywordSets(p.ID)
	if err != nil || len(sets) != 1 {
		t.Fatalf("ListKeywordSets = %v, %v", sets, err)
	}
	// Re-saving replaces rather than duplicates.
	if err := st.SaveKeywordSet(p.ID, "seed2", keywords[:1]); err != nil {
		t.Fatal(err)
	}
	sets, _ = st.ListKeywordSets(p.ID)
	if len(sets) != 1 {
		t.Fatalf("sets = %d, want 1 (replace semantics)", len(sets))
	}
	ok, count = st.HasVerifiedKeywords(p.ID)
	if !ok || count != 1 {
		t.Fatalf("after replace: %v/%d, want true/1", ok, count)
	}
}

func TestSaveKeywordSetRejectsEmpty(t *testing.T) {
	st := openTestStore(t)
	p := &Product{Name: "p"}
	if err := st.CreateProduct(p); err != nil {
		t.Fatal(err)
	}
	if err := st.SaveKeywordSet(p.ID, "empty", nil); err == nil {
		t.Fatal("empty keyword set must be rejected")
	}
}
