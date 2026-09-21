
# PS2: Implement `ListState` in HoloStream

In this assignment, you will extend HoloStream by implementing a
new state type: **`ListState`**.

`ListState` is conceptually similar to `ValueState`, but it stores a **list of
tuples** and supports both:

- **Full overwrite updates** (`Update`) that replace the entire list
- **Incremental append updates** (`Add` / `AddAll`) that append elements and
	enable an **append-only serialization optimization**

Your implementation must satisfy the required behaviors described in the code
comments and validated by unit tests.


## Learning objectives

After completing PS2, you should be able to:

- Understand how HoloStream state types interact with the user API, StateClient, and StateService
- Be familiar with the HoloStream state access path: Operator -> StateClient (cache) -> StateService -> State Backend

## Code structure

Relevant code for this assignment:

```
api/stateClient/
├── stateClient_test.go          # Required integration tests
├── ...
└── stateType/
	├── listState.go             # Your task: implement ListState (TODOs)
	├── listState_test.go        # Required unit tests
	├── valueState.go            # Reference implementation for ValueState
	└── stateType.go             # StateType interface + StateTypeBase flags
```

## Background

This assignment focuses on how HoloStream manages operator state. In PS1 you
used `ValueState`; here we use it as a reference to explain the state access
path (see figure below).

![](./holostream-state.png)

Any stateful operator accesses state through the `StateClient`. `StateClient`
lives in the operator (compute) layer and provides two key responsibilities:

- **In-memory caching** of per-key state for efficient reads/writes
- **(De)serialization** of state objects to bytes for the byte-oriented
  `StateService` APIs

`StateService` is the disaggregated state-management layer decoupled from
compute. It exposes byte-oriented APIs for local/remote state access, performs
state addressing via a lookup table, and uses a local `StateBackend` (embedded
storage engine) to persist the actual data.

At runtime, the `StateClient` cache maps user-defined keys to deserialized state
objects (e.g., `ValueState[Tuple]`). The typical lifecycle in a batch is:

1. **Fetch/prefetch:** before processing, HoloStream fetches and loads the
	required keys into the `StateClient` cache.
2. **Access/update:** user code calls `StateType` APIs on cached state objects
	(e.g., `Get`, `Set`, `Clear` on `ValueState`). Updates are applied in memory.
3. **Flush:** at the end of the batch, `StateClient` flushes only the keys that
	changed back to `StateService`.

In PS2, you will implement `ListState`, which extends this model by tracking
whether updates are full overwrites or append-only appends, enabling
append-only serialization for incremental flushes.



## What you need to implement

Only implement code under the **`TODO: your code here`** markers in
`listState.go`.

You are implementing the generic type:

```go
type ListState[V tuple.Tuple] struct { ... }
```

It must behave like a list-backed state container with correct metadata
tracking and serialization.


## Key requirements (read carefully)

These are the behaviors the autograder tests for. They are also reflected in
the detailed comments in `listState.go`.

### 1) Metadata flags (similar to `ValueState`)

`ListState` must track the common state metadata used across state types:

- **empty / hasValue**: whether the state currently holds a value
- **updated**: whether the state requires a full overwrite flush
- **deleted**: whether the state was cleared and must be deleted in the backend

Additionally, `ListState` must track whether the update history since the last
flush is **append-only**.

### 2) User API semantics

Implement these user-facing methods:

- `NewListState(vals []V) *ListState[V]`
	- Creates a new state with initial list contents
	- Must be considered an update that will eventually be flushed
	- Must *not* be marked as append-only initially

- `Get() []V`
	- Returns the full current list
	- For an empty state, returns an empty slice

- `Update(vals []V)`
	- Overwrites the entire list
	- Marks the state as a full update (overwrite)
	- This is required if the user mutates the slice returned by `Get()`

- `Add(val V)` and `AddAll(vals []V)`
	- Appends elements incrementally
	- Must be tracked as **append-only updates** (for incremental serialization)
	- Must *not* set `updated=true` (incremental appends are not overwrites)

### 3) `StateType` interface methods

Implement the internal methods used by the runtime:

- `New() StateType`
	- Allocates an **empty** `ListState` instance
	- The returned state must start with an empty list and default flags

- `IsAppended() bool`
	- Returns whether the current pending update includes append operations
		(`Add`/`AddAll`) and is eligible for append-only optimization

- `Deserialize(tupleDecoder, stateInBytes)`
	- Restores the full list from bytes
	- Must set `hasValue=true` when non-empty data is restored

- `Serialize(tupleSizer, tupleEncoder) []byte`
	- Serializes the **full list**
	- Used when the state is being overwritten (full update)

- `SerializeInc(tupleSizer, tupleEncoder) []byte`
	- Serializes **only newly appended elements**
	- Used only when the update is append-only
	- The format must be compatible with how your `Deserialize` reads a list

- `CopyFrom(other StateType)`
	- Deep-copies list contents and all relevant flags
	- This is used by caches and StateClient internals

### 4) Append-only optimization

If the state has only received appends (`Add`/`AddAll`) since the last flush,
HoloStream can flush a **merge** (incremental update) instead of overwriting the
entire list.

Your `ListState` must therefore:

- Track whether pending updates are append-only
- Remember the incremental elements that were appended
- Allow `SerializeInc` to serialize only those incremental elements

If a full overwrite happens (`Update` or a new state creation), append-only
tracking must be disabled/cleared appropriately.


## Test

You must pass BOTH the unit tests and the StateClient integration test.

### 1) Unit test: `listState_test.go`

Run:

```bash
go test -v ./api/stateClient/stateType
```

This test checks:

- Correct flag semantics for `NewListState`, `Update`, `Add`, `AddAll`, `New`
- Correct behavior of `Serialize` / `Deserialize`
- Correct behavior of `SerializeInc` for appended-only updates
- Correct deep-copy behavior of `CopyFrom`

### 2) Integration test: `stateClient_test.go`

Run:

```bash
go test -v ./api/stateClient
```

This test validates that your `ListState` cooperates with the StateClient and
StateService correctly, including:

- Merge (incremental) flush behavior after `Add`/`AddAll`
- Overwrite flush behavior after `Update`
- Delete semantics after `Clear()`


## Submission

- Do not modify the provided skeleton outside `TODO: your code here`.
- Submit `listState.go` to Gradescope. This is worth **100 points**.
- Optionally, also submit `taxi.go` in the **same** Gradescope submission for
	the bonus described below.


## Bonus (10 points): Re-implement PS1 Taxi Query using `ListState`

If you rewrite your PS1 taxi query (TumblingWindow2) to use the `ListState` you
implemented here (instead of a `ValueState` accumulator where applicable), you
will receive **10 bonus points** on top of PA2 score.

### Bonus grading

The bonus is graded by two tests in `taxi_test.go`, you receive the 10 points only if **both** pass.

- `TestTaxiCorrectness`: the same PS1 end-to-end test. Your query must
	produce the exact same PS1 outputs.
- `TestTaxiUsesListState`: checks that at least one operator in your dataflow
	uses `ListState` as its state type. A correct query that only uses
	`ValueState` will pass `TestTaxiCorrectness` but receive **0** bonus points.

Your `taxi.go` is compiled against **your own** `listState.go`, so the bonus
also depends on your `ListState` implementation working.

To run the bonus tests locally:

```bash
go test -v ./query/taxi/query
```

## Tips

- Read `valueState.go` as a reference for flag semantics and
	(de)serialization patterns.
- Let tests guide you: implement one method at a time and re-run the unit tests
	frequently.


## Appendix: Deploying a dataflow

These steps are not required for PS2, but are useful if you want to run a full HoloStream job (e.g., for the bonus).


#### __1. Define the dataflow__

   Define the streaming query at `user/user.go`. You can start with the example query at `query/examples`.

#### __2. Compile__

Compile Coordinator, Worker, Client along with the user-defined query.
```
// cd to root directory of the repo
make
```

#### __3. Start Coordinator__

The first step is to start the Coordinator for the system. The Coordinator listening endpoints (i) Control plane addr, (ii) API addr, and (iii) Metric collector addr can be configured in config.yaml file.

```
./bin/coordinator
```

#### __4. Start Workers__

Now add Workers to the system. Each Worker can hold 1 task (an instance of the operator), so the total number of Workers added should >= total parallelism of the dataflow. To start each Worker, we need to specify (i) data-plane-port and (ii) state-comm-port as command line parameters.

```
./bin/worker [data-plane-port] [state-comm-port]
```

Each Worker automically register themselves to Coordinator.

#### __5. Deploy the dataflow__

To deploy the job, we use Client to request the Coordinator. Since the dataflow is already compiled and embedded within Coordinator and Worker, Client simply notifies the Coordinator to run the job.
```
./bin/client
```
