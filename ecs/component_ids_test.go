package ecs

import (
	"reflect"
	"testing"
)

type vector2 struct {
	X, Y float64
}

type positionAlias = vector2
type velocityAlias = vector2

func TestDuplicateTypeAliasPanicsOnNewFilter2Issue512(t *testing.T) {
	world := NewWorld()
	expectPanics(t, func() {
		NewFilter2[positionAlias, velocityAlias](world)
	})
}

func TestDuplicateTypeAliasPanicsOnNewMap2Issue512(t *testing.T) {
	world := NewWorld()
	expectPanics(t, func() {
		NewMap2[positionAlias, velocityAlias](world)
	})
}

func TestDefinedTypesAreDistinctComponentsIssue512(t *testing.T) {
	world := NewWorld()
	_ = NewFilter2[Position, Velocity](world)
	_ = NewMap2[Position, Velocity](world)
}

func TestPanicIfDuplicateComponentIDsLengthMismatch(t *testing.T) {
	expectPanicsWithValue(t, "ecs: internal error: type and ID length mismatch", func() {
		panicIfDuplicateComponentIDs([]reflect.Type{reflect.TypeOf(vector2{})}, nil)
	})
}
