package ecs

import (
	"fmt"
	"reflect"
)

// panicIfDuplicateComponentIDs panics if the given component IDs are not all distinct.
// This catches type aliases that resolve to the same component type.
func panicIfDuplicateComponentIDs(types []reflect.Type, ids []ID) {
	if len(types) != len(ids) {
		panic("ecs: internal error: type and ID length mismatch")
	}
	seen := map[uint8]reflect.Type{}
	for i, id := range ids {
		if prev, ok := seen[id.id]; ok {
			panic(fmt.Sprintf(
				"ecs: component types %s and %s resolve to the same component ID;"+
					" type aliases are not distinct components — use defined types instead",
				prev, types[i],
			))
		}
		seen[id.id] = types[i]
	}
}
