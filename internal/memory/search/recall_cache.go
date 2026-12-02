package search

import (
	"maps"
	"slices"

	"github.com/mnemon-dev/mnemon/internal/memory/embed"
	"github.com/mnemon-dev/mnemon/internal/memory/model"
	"github.com/mnemon-dev/mnemon/internal/memory/store"
)

// recallCache belongs to one synchronous recall. It is discarded afterwards so
// updates, deletions and changed query vectors cannot leave stale cached state.
type recallCache struct {
	db           *store.DB
	insights     map[string]*model.Insight
	transitions  map[string][]recallTransition
	weights      IntentWeights
	similarities map[string]float64
	scoped       bool
}

func newRecallCache(db *store.DB, all []*model.Insight, queryVec []float64, weights IntentWeights) *recallCache {
	c := &recallCache{
		db: db, insights: make(map[string]*model.Insight, len(all)),
		transitions: make(map[string][]recallTransition), weights: weights,
	}
	for _, ins := range all {
		c.insights[ins.ID] = ins
	}
	if queryVec != nil {
		c.similarities = loadQuerySimilarities(db, queryVec)
	}
	return c
}

// scopeToSnapshot keeps vector anchors and graph traversal inside the
// filtered snapshot. Unfiltered recall keeps its existing behavior.
func (c *recallCache) scopeToSnapshot() {
	c.scoped = true
	maps.DeleteFunc(c.similarities, func(id string, _ float64) bool { return c.insights[id] == nil })
}

// transitionsFor keeps the complete intent-ranked neighborhood, as upstream
// requires before applying the per-anchor visit budget. Query and intent are
// fixed for this cache, so both ordering and deltas can be reused across anchors.
func (c *recallCache) transitionsFor(id string) ([]recallTransition, error) {
	if transitions, ok := c.transitions[id]; ok {
		return transitions, nil
	}
	edges, err := c.db.GetNeighborEdges(id)
	if err != nil {
		return nil, err // Failed reads may be retried by another anchor.
	}
	transitions := rankRecallTransitions(id, edges, c.weights, c.similarities)
	if c.scoped {
		transitions = slices.DeleteFunc(transitions, func(t recallTransition) bool { return c.insights[t.id] == nil })
	}
	c.transitions[id] = transitions // Retain empty neighborhoods too.
	return transitions, nil
}

func loadQuerySimilarities(db *store.DB, queryVec []float64) map[string]float64 {
	scores := make(map[string]float64)
	var decoded []float64
	// The callback only computes a scalar; it never re-enters the single-conn DB.
	// Consume each vector immediately so the next row can reuse its decode buffer.
	err := db.ScanEmbeddings(func(id string, blob []byte) bool {
		if vec := embed.DeserializeVectorInto(blob, decoded); vec != nil {
			decoded = vec
			scores[id] = embed.CosineSimilarity(queryVec, vec)
		}
		return true
	})
	if err != nil {
		return nil // preserve recall's keyword-only fallback on embedding failure
	}
	return scores
}
