package stateType

import (
	"reflect"
	"testing"

	"github.com/CS-551/HoloStream/api/tuple"
	"github.com/CS-551/HoloStream/internal/network"
)

// Use Tuple1[int] for testing
type TestTuple = tuple.Tuple1[int]

// Helper function to create new TestTuple
func newTestTuple(val int) *TestTuple {
	return tuple.NewTuple1(val)
}

// Codec helpers using the real network package logic
// We need to pass the proper type parameter to GetTuple* functions.
// Since T in GetTuple* constraints is `tuple.Tuple`, we must pass `*TestTuple`.
func getTestTupleSizer() network.TupleSizer {
	return network.CreateSizer(reflect.TypeFor[TestTuple]())
}

func getTestTupleEncoder() network.TupleEncoder {
	return network.CreateEncoder(reflect.TypeFor[TestTuple]())
}

func getTestTupleDecoder() network.TupleDecoder {
	return network.CreateDecoder(reflect.TypeFor[TestTuple]())
}

func TestNewListState(t *testing.T) {
	initialVals := []*TestTuple{newTestTuple(1), newTestTuple(2)}
	ls := NewListState(initialVals)

	got := ls.Get()
	if len(got) != 2 {
		t.Fatalf("Expected length 2, got %d", len(got))
	}
	if got[0].V1 != 1 || got[1].V1 != 2 {
		t.Errorf("Unexpected content in initial list")
	}

	if !ls.IsUpdated() {
		t.Errorf("NewListState should set updated=true")
	}
	if ls.IsAppended() {
		t.Errorf("NewListState should not set appended=true initially")
	}
}

func TestGet(t *testing.T) {
	vals := []*TestTuple{newTestTuple(10)}
	ls := NewListState(vals)

	got := ls.Get()
	if !reflect.DeepEqual(got, vals) {
		t.Errorf("Get returned unexpected slice")
	}
}

func TestUpdate(t *testing.T) {
	ls := NewListState([]*TestTuple{newTestTuple(1)})

	newVals := []*TestTuple{newTestTuple(3), newTestTuple(4)}
	ls.Update(newVals)

	got := ls.Get()
	if len(got) != 2 || got[0].V1 != 3 {
		t.Errorf("Update failed to overwrite list")
	}

	if !ls.IsUpdated() {
		t.Errorf("Update should set updated=true")
	}
}

func TestAdd(t *testing.T) {
	ls := NewListState([]*TestTuple{newTestTuple(1)})
	ls.updated = false

	ls.Add(newTestTuple(2))

	got := ls.Get()
	if len(got) != 2 {
		t.Fatalf("Expected list length 2, got %d", len(got))
	}
	if got[1].V1 != 2 {
		t.Errorf("Expected second element to be 2")
	}

	if !ls.IsAppended() {
		t.Errorf("Add should set appended=true")
	}
	if ls.IsUpdated() {
		t.Errorf("Add should not set updated=true")
	}
}

func TestAddAll(t *testing.T) {
	ls := NewListState([]*TestTuple{newTestTuple(1)})
	ls.updated = false

	ls.AddAll([]*TestTuple{newTestTuple(2), newTestTuple(3)})

	got := ls.Get()
	if len(got) != 3 {
		t.Fatalf("Expected list length 3, got %d", len(got))
	}
	if got[2].V1 != 3 {
		t.Errorf("Expected last element to be 3")
	}

	if !ls.IsAppended() {
		t.Errorf("AddAll should set appended=true")
	}
	if ls.IsUpdated() {
		t.Errorf("AddAll should not set updated=true")
	}
}

func TestNew(t *testing.T) {
	ls := NewListState([]*TestTuple{newTestTuple(1)})
	emptyState := ls.New()

	newListState, ok := emptyState.(*ListState[*TestTuple])
	if !ok {
		t.Fatalf("New() did not return *ListState")
	}

	if len(newListState.Get()) != 0 {
		t.Errorf("New() should return state with empty list")
	}
	if newListState.HasValue() {
		t.Errorf("New() should return state with hasValue=false")
	}
	if newListState.IsUpdated() {
		t.Errorf("New() should return state with updated=false")
	}
}

func TestIsAppended(t *testing.T) {
	ls := NewListState([]*TestTuple{newTestTuple(1)})
	if ls.IsAppended() {
		t.Errorf("Newly created list state should have appended=false")
	}

	ls.Add(newTestTuple(2))
	if !ls.IsAppended() {
		t.Errorf("After Add(), IsAppended should be true")
	}
}

func TestSerializeDeserialize(t *testing.T) {
	original := NewListState([]*TestTuple{newTestTuple(10), newTestTuple(20)})

	bytes := original.Serialize(getTestTupleSizer(), getTestTupleEncoder())

	restored := original.New().(*ListState[*TestTuple])
	restored.Deserialize(getTestTupleDecoder(), bytes)

	got := restored.Get()
	if len(got) != 2 {
		t.Fatalf("Deserialized list length mismatch. Want 2, got %d", len(got))
	}
	if got[0].V1 != 10 || got[1].V1 != 20 {
		t.Errorf("Deserialized content mismatch")
	}
	if !restored.hasValue {
		t.Errorf("Restored state should have hasValue=true")
	}
}

func TestSerializeInc(t *testing.T) {
	ls := NewListState([]*TestTuple{newTestTuple(1)})
	ls.updated = false

	ls.AddAll([]*TestTuple{newTestTuple(2), newTestTuple(3)})

	bytes := ls.SerializeInc(getTestTupleSizer(), getTestTupleEncoder())

	// Create a new state just to use its Deserialize method to check the
	// content
	// SerializeInc result is basically a list of serialized tuples,
	// which matches the format Deserialize expects for a full list
	tempState := ls.New().(*ListState[*TestTuple])
	tempState.Deserialize(getTestTupleDecoder(), bytes)

	got := tempState.Get()
	if len(got) != 2 {
		t.Fatalf("Expected 2 incremental items, got %d", len(got))
	}

	if got[0].V1 != 2 || got[1].V1 != 3 {
		t.Errorf(
			"SerializeInc encoded wrong values. Got %v, %v; Want 2, 3",
			got[0].V1,
			got[1].V1,
		)
	}
}

func TestDeserializeAndSerializeInc(t *testing.T) {
	original := NewListState([]*TestTuple{newTestTuple(10), newTestTuple(20)})
	bytes := original.Serialize(getTestTupleSizer(), getTestTupleEncoder())
	restored := original.New().(*ListState[*TestTuple])
	restored.Deserialize(getTestTupleDecoder(), bytes)

	restored.Add(newTestTuple(30))

	incBytes := restored.SerializeInc(
		getTestTupleSizer(),
		getTestTupleEncoder(),
	)

	// Deserialize the incremental bytes to check the content
	tempState := restored.New().(*ListState[*TestTuple])
	tempState.Deserialize(getTestTupleDecoder(), incBytes)

	got := tempState.Get()
	if len(got) != 1 {
		t.Fatalf("Expected 1 incremental item, got %d", len(got))
	}
	if got[0].V1 != 30 {
		t.Errorf(
			"Deserialize(SerializeInc) mismatch. Got %v; Want 30",
			got[0].V1,
		)
	}
}

func TestCopyFrom(t *testing.T) {
	src := NewListState([]*TestTuple{newTestTuple(100)})
	src.Add(newTestTuple(200))

	dest := src.New().(*ListState[*TestTuple])
	dest.CopyFrom(src)

	if len(dest.Get()) != 2 {
		t.Errorf("CopyFrom failed to copy list content")
	}
	if dest.Get()[1].V1 != 200 {
		t.Errorf("CopyFrom content mismatch")
	}
	if dest.HasValue() != src.HasValue() {
		t.Errorf("CopyFrom failed copy hasValue flag")
	}
	if dest.IsUpdated() != src.IsUpdated() {
		t.Errorf("CopyFrom failed copy updated flag")
	}
	if dest.IsDeleted() != src.IsDeleted() {
		t.Errorf("CopyFrom failed copy deleted flag")
	}
	if dest.IsAppended() != src.IsAppended() {
		t.Errorf("CopyFrom failed copy appended flag")
	}
}
