package stateType

import (
	"github.com/CS-551/HoloStream/api/tuple"
	"github.com/CS-551/HoloStream/internal/network"
)

// ListState is a StateType that holds a list of tuples. It supports both full
// updates (replacing the entire list) and incremental updates (appending to the
// list). If only append operations are performed, ListState should optimize
// serialization by only serializing the new appended elements instead of the
// entire list.

type ListState[V tuple.Tuple] struct {
	*StateTypeBase[V]

	/*
		Similar to ValueState, ListState maintains metadata to indicate if the
		state (i) is empty, (ii) has been updated, and (iii) has been deleted.
		These flags determine the behavior of the state during user API calls
		and serialization. Besides these common metadata, ListState also tracks
		(iv) whether all updates were append operations, which can be used for
		optimization at the serialization stage - if all updates are appends,
		we can choose to only serialize the new appended elements instead of the
		entire list. You should define any additional required metadata to track
		the type of updates and support append-only serialization optimization.
	*/

	// TODO: your code here
}

var _ StateType = (*ListState[tuple.Tuple])(nil)

/******************************************************************************
				ListState API for users (not interface method)
******************************************************************************/

// Create a new ListState instance with initial values. Creating a new instance
// by user is always considered as an update that needs to be eventually flushed
func NewListState[V tuple.Tuple](vals []V) *ListState[V] {

	// TODO: your code here
	return nil
}

// Get the full list of values
func (v *ListState[V]) Get() []V {

	// TODO: your code here
	return nil
}

// Overwrite the list with new values
// Notes on user required behaviors: if users directly update the list returned
// by Get(), the system will not be able to track the update and thus will not
// flush the updated state to the state service. Therefore, users must call
// Update() after modifying the list to ensure the update is tracked and flushed
func (v *ListState[V]) Update(vals []V) {

	// TODO: your code here
}

// Append a new value to the list
// Notes on user required behaviors: if users directly append to the list
// returned by Get(), Update() must be called to ensure the update is tracked.
// However, this append won't be recognized as an incremental update with append
// -only optimizations. Users must call Add()/AddAll() to ensure the append is
// tracked as incremental updates
func (v *ListState[V]) Add(val V) {

	// TODO: your code here
}

// Append multiple values to the list
func (v *ListState[V]) AddAll(vals []V) {

	// TODO: your code here
}

/******************************************************************************
			    Implement StateType interface for internal use
******************************************************************************/

// Allocate an empty ListState instance (no initial values). This is a struct
// method instead of a instance method because it's used for allocating new
// instances based on an existing instance
func (v *ListState[V]) New() StateType {

	// TODO: your code here
	return nil
}

// Check if there is any append operation (Add/AddAll) in the update
func (v *ListState[V]) IsAppended() bool {

	// TODO: your code here
	return false
}

// Self initialization by deserializing from raw bytes. tupleDecoder func is
// provided to decode single tuples
func (v *ListState[V]) Deserialize(
	tupleDecoder network.TupleDecoder,
	stateInBytes []byte,
) {

	// TODO: your code here
}

// Serialize self into bytes. tupleSizer and tupleEncoder funcs are provided to
// serialize single tuples and calculate their sizes for serialization
func (v *ListState[V]) Serialize(
	tupleSizer network.TupleSizer,
	tupleEncoder network.TupleEncoder,
) []byte {

	// TODO: your code here
	return nil
}

// Serialize only the incremental update (newly appended elements) into bytes.
// This is used only when the state update is append-only (e.g. IsAppended() ==
// true and IsUpdated() == false)
func (v *ListState[V]) SerializeInc(
	tupleSizer network.TupleSizer,
	tupleEncoder network.TupleEncoder,
) []byte {

	// TODO: your code here
	return nil
}

// Self setup by deep copy another ListState instance
func (v *ListState[V]) CopyFrom(other StateType) {

	// TODO: your code here
}
