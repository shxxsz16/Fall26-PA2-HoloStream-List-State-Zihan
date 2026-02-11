package stateClient_test

import (
	"log"
	"testing"

	"github.com/CS-551/HoloStream/api/dataflow"
	sc "github.com/CS-551/HoloStream/api/stateClient"
	"github.com/CS-551/HoloStream/api/stateClient/stateType"
	"github.com/CS-551/HoloStream/api/tuple"
	"github.com/CS-551/HoloStream/internal/configuration"
	"github.com/CS-551/HoloStream/state"
	"github.com/CS-551/HoloStream/state/stateBackend"
	testutils "github.com/CS-551/HoloStream/test/testUtils"
)

// Test list state and merge operations: Add(), AddAll(), Update(), Clear()
func TestSimpleStateClient_ListStateAndMerge(t *testing.T) {

	config := configuration.Default()
	config.StateBackendType = "pebble"
	pebbleBackend := stateBackend.NewPebbleStateBackend(config)
	stateService := &state.StateService{
		Config:           config,
		StateBackendImpl: pebbleBackend,
	}
	operatorId := uint16(1)

	// Init StateClient and register a state
	stateClient := sc.NewStateClient[string](
		sc.SimpleStateClient,
	)
	stateId := sc.RegisterState[*stateType.ListState[*tuple.Tuple1[int]]](
		stateClient,
	)
	stateClient.Setup(operatorId, stateService, config)

	// First write some data into state service
	keys := []string{"key1", "key2"}
	stateClient.FetchSimpleState(keys, []uint16{stateId})

	// Set initial value for "key1" and "key2"
	state1 := stateClient.GetSimpleState(stateId, "key1").(*stateType.ListState[*tuple.Tuple1[int]])
	state1.Add(tuple.NewTuple1(100))
	state2 := stateClient.GetSimpleState(stateId, "key2").(*stateType.ListState[*tuple.Tuple1[int]])
	state2.Add(tuple.NewTuple1(200))

	// Flush cache to state service
	numOverwrite, numMerge, numDelete := stateClient.FlushSimpleState()
	if numOverwrite != 0 || numMerge != 2 || numDelete != 0 {
		t.Fatalf("expected 2 merged keys, got %v", numMerge)
	}

	// Now fetch them again and apply append operation
	stateClient.FetchSimpleState(keys, []uint16{stateId})

	state1 = stateClient.GetSimpleState(stateId, "key1").(*stateType.ListState[*tuple.Tuple1[int]])
	list1 := state1.Get()
	if len(list1) != 1 || list1[0].V1 != 100 {
		t.Fatalf("expected key1=[100], got %v", list1)
	}
	state2 = stateClient.GetSimpleState(stateId, "key2").(*stateType.ListState[*tuple.Tuple1[int]])
	list2 := state2.Get()
	if len(list2) != 1 || list2[0].V1 != 200 {
		t.Fatalf("expected key2=[200], got %v", list2)
	}

	// Append new values
	state1.Add(tuple.NewTuple1(101))
	state1.Add(tuple.NewTuple1(102))
	state2.Add(tuple.NewTuple1(201))

	// Flush cache to state service
	numOverwrite, numMerge, numDelete = stateClient.FlushSimpleState()
	if numOverwrite != 0 || numMerge != 2 || numDelete != 0 {
		t.Fatalf("expected 2 merged keys, got %v", numMerge)
	}

	// Fetch again to verify the values
	stateClient.FetchSimpleState(keys, []uint16{stateId})

	state1 = stateClient.GetSimpleState(stateId, "key1").(*stateType.ListState[*tuple.Tuple1[int]])
	list1 = state1.Get()
	if len(list1) != 3 ||
		list1[0].V1 != 100 ||
		list1[1].V1 != 101 ||
		list1[2].V1 != 102 {
		t.Fatalf("expected key1=[100,101,102], got %v", list1)
	}
	state2 = stateClient.GetSimpleState(stateId, "key2").(*stateType.ListState[*tuple.Tuple1[int]])
	list2 = state2.Get()
	if len(list2) != 2 ||
		list2[0].V1 != 200 ||
		list2[1].V1 != 201 {
		t.Fatalf("expected key2=[200,201], got %v", list2)
	}

	state1.AddAll([]*tuple.Tuple1[int]{
		tuple.NewTuple1(103),
		tuple.NewTuple1(104),
	})
	state2.AddAll([]*tuple.Tuple1[int]{
		tuple.NewTuple1(202),
		tuple.NewTuple1(203),
	})

	numOverwrite, numMerge, numDelete = stateClient.FlushSimpleState()
	if numOverwrite != 0 || numMerge != 2 || numDelete != 0 {
		t.Fatalf("expected 2 merged keys, got %v", numMerge)
	}

	// Fetch again to verify the values
	stateClient.FetchSimpleState(keys, []uint16{stateId})

	state1 = stateClient.GetSimpleState(stateId, "key1").(*stateType.ListState[*tuple.Tuple1[int]])
	list1 = state1.Get()
	if len(list1) != 5 ||
		list1[0].V1 != 100 ||
		list1[1].V1 != 101 ||
		list1[2].V1 != 102 ||
		list1[3].V1 != 103 ||
		list1[4].V1 != 104 {
		t.Fatalf("expected key1=[100,101,102,103,104], got %v", list1)
	}
	state2 = stateClient.GetSimpleState(stateId, "key2").(*stateType.ListState[*tuple.Tuple1[int]])
	list2 = state2.Get()
	if len(list2) != 4 ||
		list2[0].V1 != 200 ||
		list2[1].V1 != 201 ||
		list2[2].V1 != 202 ||
		list2[3].V1 != 203 {
		t.Fatalf("expected key2=[200,201,202,203], got %v", list2)
	}

	// Change the list1 and override list 2 with a new list
	state1.Update(list1[:2])
	state2.Update([]*tuple.Tuple1[int]{
		tuple.NewTuple1(801),
		tuple.NewTuple1(802),
	})
	numOverwrite, numMerge, numDelete = stateClient.FlushSimpleState()
	if numOverwrite != 2 || numMerge != 0 || numDelete != 0 {
		t.Fatalf("expected 2 overwritten keys, got %v", numOverwrite)
	}

	// Fetch again to verify the values
	stateClient.FetchSimpleState(keys, []uint16{stateId})

	state1 = stateClient.GetSimpleState(stateId, "key1").(*stateType.ListState[*tuple.Tuple1[int]])
	list1 = state1.Get()
	if len(list1) != 2 ||
		list1[0].V1 != 100 ||
		list1[1].V1 != 101 {
		t.Fatalf("expected key1=[100,101], got %v", list1)
	}
	state2 = stateClient.GetSimpleState(stateId, "key2").(*stateType.ListState[*tuple.Tuple1[int]])
	list2 = state2.Get()
	if len(list2) != 2 ||
		list2[0].V1 != 801 ||
		list2[1].V1 != 802 {
		t.Fatalf("expected key2=[801,802], got %v", list2)
	}

	// Delete key1 and add more values to key2
	state1.Clear()
	state2.AddAll([]*tuple.Tuple1[int]{
		tuple.NewTuple1(803),
		tuple.NewTuple1(804),
	})
	numOverwrite, numMerge, numDelete = stateClient.FlushSimpleState()
	if numOverwrite != 0 || numMerge != 1 || numDelete != 1 {
		t.Fatalf(
			"expected 1 merged key and 1 deleted key, got %v, %v, %v",
			numOverwrite,
			numMerge,
			numDelete,
		)
	}

	// Fetch again to verify the values
	stateClient.FetchSimpleState(keys, []uint16{stateId})

	state1 = stateClient.GetSimpleState(stateId, "key1").(*stateType.ListState[*tuple.Tuple1[int]])
	list1 = state1.Get()
	if len(list1) != 0 {
		t.Fatalf("expected key1=[], got %v", list1)
	}
	state2 = stateClient.GetSimpleState(stateId, "key2").(*stateType.ListState[*tuple.Tuple1[int]])
	list2 = state2.Get()
	if len(list2) != 4 ||
		list2[0].V1 != 801 ||
		list2[1].V1 != 802 ||
		list2[2].V1 != 803 ||
		list2[3].V1 != 804 {
		t.Fatalf("expected key2=[801,802,803,804], got %v", list2)
	}

	// Cleanup
	pebbleBackend.Close()
	testutils.CleanUpDataFolder()
}

// Test list state and merge operations: Add(), AddAll(), Update(), Clear()
func TestWindowStateClient_ListStateAndMerge(t *testing.T) {

	config := configuration.Default()
	config.StateBackendType = "pebble"
	pebbleBackend := stateBackend.NewPebbleStateBackend(config)
	stateService := &state.StateService{
		Config:           config,
		StateBackendImpl: pebbleBackend,
	}
	operatorId := uint16(1)

	// Init StateClient and register a state
	stateClient := sc.NewStateClient[string](
		sc.WindowStateClient,
	)
	stateId := sc.RegisterState[*stateType.ListState[*tuple.Tuple1[int]]](
		stateClient,
	)
	stateClient.Setup(operatorId, stateService, config)

	// First write some data into state service
	keys := []string{"key1", "key2"}
	timestamps := []int64{10, 20}
	numKeysFetched := stateClient.FetchWindowState(
		keys,
		timestamps,
		[]uint16{stateId},
	)
	if numKeysFetched != 2 {
		t.Fatalf("expected 2 fetched keys, got %v", numKeysFetched)
	}

	// Set initial value for "key1" and "key2"
	state1 := stateClient.GetWindowState(stateId, "key1", 10).(*stateType.ListState[*tuple.Tuple1[int]])
	state1.Add(tuple.NewTuple1(100))
	state2 := stateClient.GetWindowState(stateId, "key2", 20).(*stateType.ListState[*tuple.Tuple1[int]])
	state2.Add(tuple.NewTuple1(200))

	// Flush cache to state service
	numOverwrite, numMerge, numDelete := stateClient.FlushWindowState()
	if numOverwrite != 0 || numMerge != 2 || numDelete != 0 {
		t.Fatalf("expected 2 merged keys, got %v", numMerge)
	}

	// Now fetch them again and apply AddAll() operation
	numKeysFetched = stateClient.FetchWindowState(
		keys,
		timestamps,
		[]uint16{stateId},
	)
	if numKeysFetched != 2 {
		t.Fatalf("expected 2 fetched keys, got %v", numKeysFetched)
	}

	state1 = stateClient.GetWindowState(stateId, "key1", 10).(*stateType.ListState[*tuple.Tuple1[int]])
	list1 := state1.Get()
	if len(list1) != 1 || list1[0].V1 != 100 {
		t.Fatalf("expected key1=[100], got %v", list1)
	}
	state2 = stateClient.GetWindowState(stateId, "key2", 20).(*stateType.ListState[*tuple.Tuple1[int]])
	list2 := state2.Get()
	if len(list2) != 1 || list2[0].V1 != 200 {
		t.Fatalf("expected key2=[200], got %v", list2)
	}

	// Append new values
	state1.AddAll([]*tuple.Tuple1[int]{
		tuple.NewTuple1(101),
		tuple.NewTuple1(102),
	})
	state2.AddAll([]*tuple.Tuple1[int]{
		tuple.NewTuple1(201),
		tuple.NewTuple1(202),
	})

	// Flush cache to state service
	numOverwrite, numMerge, numDelete = stateClient.FlushWindowState()
	if numOverwrite != 0 || numMerge != 2 || numDelete != 0 {
		t.Fatalf("expected 2 merged keys, got %v", numMerge)
	}

	// Fetch again to verify the values, and then apply Update() and Clear()
	// operations
	numKeysFetched = stateClient.FetchWindowState(
		keys,
		timestamps,
		[]uint16{stateId},
	)
	if numKeysFetched != 2 {
		t.Fatalf("expected 2 fetched keys, got %v", numKeysFetched)
	}

	state1 = stateClient.GetWindowState(stateId, "key1", 10).(*stateType.ListState[*tuple.Tuple1[int]])
	list1 = state1.Get()
	if len(list1) != 3 ||
		list1[0].V1 != 100 ||
		list1[1].V1 != 101 ||
		list1[2].V1 != 102 {
		t.Fatalf("expected key1=[100,101,102], got %v", list1)
	}
	state2 = stateClient.GetWindowState(stateId, "key2", 20).(*stateType.ListState[*tuple.Tuple1[int]])
	list2 = state2.Get()
	if len(list2) != 3 ||
		list2[0].V1 != 200 ||
		list2[1].V1 != 201 ||
		list2[2].V1 != 202 {
		t.Fatalf("expected key2=[200,201,202], got %v", list2)
	}

	state1.Update(list1[:2])
	state2.Clear()

	numOverwrite, numMerge, numDelete = stateClient.FlushWindowState()
	if numOverwrite != 1 || numMerge != 0 || numDelete != 1 {
		t.Fatalf("expected 1 overwritten key and 1 deleted key, got %v, %v, %v",
			numOverwrite,
			numMerge,
			numDelete,
		)
	}

	// Fetch again to verify the values
	numKeysFetched = stateClient.FetchWindowState(
		keys,
		timestamps,
		[]uint16{stateId},
	)
	if numKeysFetched != 2 {
		t.Fatalf("expected 2 fetched keys, got %v", numKeysFetched)
	}

	state1 = stateClient.GetWindowState(stateId, "key1", 10).(*stateType.ListState[*tuple.Tuple1[int]])
	list1 = state1.Get()
	if len(list1) != 2 ||
		list1[0].V1 != 100 ||
		list1[1].V1 != 101 {
		t.Fatalf("expected key1=[100,101], got %v", list1)
	}
	state2 = stateClient.GetWindowState(stateId, "key2", 20).(*stateType.ListState[*tuple.Tuple1[int]])
	list2 = state2.Get()
	if len(list2) != 0 {
		t.Fatalf("expected key2=[], got %v", list2)
	}

	// Cleanup
	pebbleBackend.Close()
	testutils.CleanUpDataFolder()
}

// Test list state with aggregator to simulate window operators:
// NewFunc(), AddFunc(), OutFunc()
func TestWindowStateClient_ListStateWithAggregator(t *testing.T) {

	config := configuration.Default()
	config.StateBackendType = "pebble"
	pebbleBackend := stateBackend.NewPebbleStateBackend(config)
	stateService := &state.StateService{
		Config:           config,
		StateBackendImpl: pebbleBackend,
	}
	operatorId := uint16(1)

	// Init StateClient and register a state
	stateClient := sc.NewStateClient[string](
		sc.WindowStateClient,
	)
	stateId := sc.RegisterState[*stateType.ListState[*tuple.Tuple1[int]]](
		stateClient,
	)
	stateClient.Setup(operatorId, stateService, config)

	// Define the aggregator functions
	aggregator := dataflow.NewAggregator(
		// NewFunc()
		func() *stateType.ListState[*tuple.Tuple1[int]] {
			tupleList := []*tuple.Tuple1[int]{
				tuple.NewTuple1(100),
				tuple.NewTuple1(200),
			}
			return stateType.NewListState(tupleList)
		},
		// AddFunc() - only define append operation
		func(state *stateType.ListState[*tuple.Tuple1[int]], in *tuple.Tuple1[int]) *stateType.ListState[*tuple.Tuple1[int]] {

			// Output cannot be the direct reference of input value
			newVal := in.Copy().(*tuple.Tuple1[int])
			state.Add(newVal)
			return state
		},
		// OutFunc() - return the length of the list
		func(state *stateType.ListState[*tuple.Tuple1[int]]) *tuple.Tuple1[int] {
			list := state.Get()
			if len(list) == 0 {
				log.Fatalln("list state is empty")
			}
			list[0].V1 = len(list)
			return list[0]
		},
		// MergeFunc() - not used
		func(state1 *stateType.ListState[*tuple.Tuple1[int]], state2 *stateType.ListState[*tuple.Tuple1[int]]) *stateType.ListState[*tuple.Tuple1[int]] {
			return state1
		},
	)

	// First flush the state by aggregator.NewFunc()
	keys := []string{"key1"}
	timestamps := []int64{10}
	numKeysFetched := stateClient.FetchWindowState(
		keys,
		timestamps,
		[]uint16{stateId},
	)
	if numKeysFetched != 1 {
		t.Fatalf("expected 1 fetched key, got %v", numKeysFetched)
	}

	state := stateClient.GetWindowState(stateId, "key1", 10).(*stateType.ListState[*tuple.Tuple1[int]])
	if state.HasValue() {
		t.Errorf("expected state to be empty")
	}
	state.CopyFrom(aggregator.NewFunc())

	numOverwrite, numMerge, numDelete := stateClient.FlushWindowState()
	if numOverwrite != 1 || numMerge != 0 || numDelete != 0 {
		t.Fatalf("expected 1 overwritten key, got %v", numOverwrite)
	}

	// Fetch again to verify the values
	numKeysFetched = stateClient.FetchWindowState(
		keys,
		timestamps,
		[]uint16{stateId},
	)
	if numKeysFetched != 1 {
		t.Fatalf("expected 1 fetched key, got %v", numKeysFetched)
	}

	state = stateClient.GetWindowState(stateId, "key1", 10).(*stateType.ListState[*tuple.Tuple1[int]])
	list := state.Get()
	if len(list) != 2 ||
		list[0].V1 != 100 ||
		list[1].V1 != 200 {
		t.Fatalf("expected key1=[100,200], got %v", list)
	}

	// Now apply aggregator.AddFunc()
	state.CopyFrom(aggregator.AddFunc(state, tuple.NewTuple1(300)))
	state.CopyFrom(aggregator.AddFunc(state, tuple.NewTuple1(400)))

	numOverwrite, numMerge, numDelete = stateClient.FlushWindowState()
	if numOverwrite != 0 || numMerge != 1 || numDelete != 0 {
		t.Fatalf("expected 1 merged key, got %v", numMerge)
	}

	// Fetch again to verify the values
	numKeysFetched = stateClient.FetchWindowState(
		keys,
		timestamps,
		[]uint16{stateId},
	)
	if numKeysFetched != 1 {
		t.Fatalf("expected 1 fetched key, got %v", numKeysFetched)
	}

	state = stateClient.GetWindowState(stateId, "key1", 10).(*stateType.ListState[*tuple.Tuple1[int]])
	list = state.Get()
	if len(list) != 4 ||
		list[0].V1 != 100 ||
		list[1].V1 != 200 ||
		list[2].V1 != 300 ||
		list[3].V1 != 400 {
		t.Fatalf("expected key1=[100,200,300,400], got %v", list)
	}

	// Now apply aggregator.OutFunc()
	out := aggregator.OutFunc(state)
	if out.V1 != 4 {
		t.Fatalf("expected output=4, got %v", out.V1)
	}

	// Cleanup
	pebbleBackend.Close()
	testutils.CleanUpDataFolder()
}
