package search

import (
	"fmt"
	"testing"
	"time"

	"github.com/mnemon-dev/mnemon/internal/memory/embed"
)

func TestScopedRecallVectorAnchorsSkipOutOfScopeHits(t *testing.T) {
	db := testDB(t)
	now := time.Now().UTC()
	// The target is old and shares no query keyword, so only its vector can anchor it.
	insertInsight(t, db, "target", "quarterly ledger", "prod", 3, nil, now.Add(-48*time.Hour))
	if err := db.UpdateEmbedding("target", embed.SerializeVector([]float64{0.6, 0.8})); err != nil {
		t.Fatal(err)
	}
	// Newer in-scope insights take every time anchor.
	for i := 0; i < anchorTopK; i++ {
		insertInsight(t, db, fmt.Sprintf("recent-%02d", i), "office plants", "prod", 3, nil, now.Add(time.Duration(i)*time.Minute))
	}
	// Closer out-of-scope vectors take every vector anchor unless the scope removes them.
	for i := 0; i < anchorTopK+5; i++ {
		id := fmt.Sprintf("sandbox-%02d", i)
		insertInsight(t, db, id, "sandbox fixture", "sandbox", 3, nil, now.Add(-72*time.Hour))
		if err := db.UpdateEmbedding(id, embed.SerializeVector([]float64{1, 0})); err != nil {
			t.Fatal(err)
		}
	}
	all, err := db.GetAllActiveInsights()
	if err != nil {
		t.Fatal(err)
	}
	resp, err := IntentAwareRecallFrom(db, all, "zebra", []float64{1, 0}, nil, 100, nil, RecallFilter{Source: "prod"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, r := range resp.Results {
		if r.Insight.Source != "prod" {
			t.Fatalf("out-of-scope result %s from %s", r.Insight.ID, r.Insight.Source)
		}
		found = found || r.Insight.ID == "target"
	}
	if !found {
		t.Fatalf("in-scope vector match lost behind out-of-scope hits: %d results", len(resp.Results))
	}
}
