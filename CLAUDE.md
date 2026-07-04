# LRU Cache with TTL — Implementation Plan

## Context

Build a thread-safe LRU cache in Go with TTL support, demonstrated via a CLI program. The cache uses the classic doubly-linked list + hash map approach for O(1) operations, with per-entry expiration. Keys are strings, values are `any`.

## Data Structures

### `entry` (unexported struct)
- `key string` — needed for O(1) eviction (look up the map entry from the list node)
- `value any`
- `expiresAt time.Time` — zero value means no TTL
- `prev, next *entry` — doubly-linked list pointers

### `LRUCache` (exported struct)
- `capacity int`
- `items map[string]*entry` — hash map for O(1) lookup
- `head, tail *entry` — sentinel nodes for the doubly-linked list (avoids nil checks)
- `mu sync.Mutex` — all operations mutate state, so a plain Mutex (not RWMutex) is correct
- `defaultTTL time.Duration` — applied to all entries; zero means no expiration

## API

| Method | Signature | Description |
|--------|-----------|-------------|
| `NewLRUCache` | `(capacity int, defaultTTL time.Duration) *LRUCache` | Constructor; initializes sentinels and map |
| `Get` | `(key string) (any, bool)` | Returns value + found. Moves to front on hit. Returns miss if expired |
| `Put` | `(key string, value any)` | Inserts or updates. Moves to front. Evicts LRU if over capacity |
| `Delete` | `(key string) bool` | Removes entry, returns whether it existed |
| `Len` | `() int` | Current number of (non-expired) entries |

### Expiration strategy
- **Lazy eviction on access**: `Get` checks `expiresAt`; if past, removes the entry and returns a miss.
- **Lazy eviction on insert**: `Put` checks the tail (LRU) for expiration before capacity-evicting, cleaning up stale entries first.
- No background goroutine — keeps the implementation simple and deterministic for the CLI demo.

## File Structure

All code in a single `main.go` (this is a CLI demo, not a reusable library):

```
main.go
├── type entry struct { ... }
├── type LRUCache struct { ... }
├── func NewLRUCache(...)
├── func (c *LRUCache) Get(...)
├── func (c *LRUCache) Put(...)
├── func (c *LRUCache) Delete(...)
├── func (c *LRUCache) Len(...)
├── // internal helpers: moveToFront, addToFront, removeTail, removeEntry
└── func main()  — demo scenario
```

## Internal Helpers (unexported methods)

- `addToFront(e *entry)` — insert after head sentinel
- `removeEntry(e *entry)` — unlink from list
- `moveToFront(e *entry)` — `removeEntry` + `addToFront`
- `removeTail() *entry` — remove node before tail sentinel, delete from map, return it
- `isExpired(e *entry) bool` — checks `expiresAt` against `time.Now()`

## CLI Demo (`main()`)

The demo will exercise and print results for:
1. Create a cache with capacity 3 and 2-second TTL
2. Put 3 entries, print cache state
3. Get an entry (hit), print result
4. Put a 4th entry — triggers LRU eviction, print what was evicted
5. Sleep 3 seconds, then Get an entry — demonstrates TTL expiration
6. Show final `Len()`

Output will use `fmt.Printf` with clear labels so the behavior is easy to follow in the terminal.

## Go Module

Need to run `go mod init lru-cache` to create the `go.mod` file.

## Verification

1. `go build ./...` — compiles cleanly
2. `go run main.go` — run the demo, verify output shows:
   - Correct insertion and retrieval
   - LRU eviction when capacity exceeded
   - TTL expiration after sleep
3. `go vet ./...` — no issues
