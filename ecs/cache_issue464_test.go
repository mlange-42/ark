package ecs

import "testing"

func TestCachedQueryPreselectsRelationTablesIssue464(t *testing.T) {
	world := NewWorld()
	mapper := NewMap2[Position, ChildOf](world)

	targets := make([]Entity, 5)
	for i := range targets {
		targets[i] = world.NewEntity()
	}
	for i, target := range targets {
		mapper.NewEntity(&Position{X: float64(i)}, &ChildOf{}, RelIdx(1, target))
	}

	filter := NewFilter2[Position, ChildOf](world).Register()
	cache := world.storage.getRegisteredFilter(filter.filter.cache)
	expectEqual(t, 5, len(cache.tables.tables))

	relations := relationSlice{RelIdx(1, targets[2])}.ToRelations(
		world, &filter.filter.mask, filter.ids, filter.relations[:filter.numRelations], true,
	)
	expectEqual(t, 1, len(relations))

	preselected := cachedQueryTables(&world.storage, cache, &filter.filter, relations)
	expectEqual(t, 1, len(preselected))

	query := filter.Query(RelIdx(1, targets[2]))
	expectEqual(t, 1, query.Count())

	cnt := 0
	for query.Next() {
		cnt++
	}
	expectEqual(t, 1, cnt)
}