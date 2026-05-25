# go-labs

A collection of zero-dependency generic Go libraries (Go 1.22+).

Each sub-package is an independent Go module — install exactly what you need:

```bash
go get github.com/bkmashiro/go-labs/lrucache@latest
```

## Libraries

### Data Structures
| Package | Description |
|---------|-------------|
| [`lrucache`](./lrucache) | Generic LRU cache with per-entry TTL |
| [`set`](./set) | Generic mathematical set (union, intersect, diff) |
| [`heap`](./heap) | Generic binary min/max heap with O(n) heapify |
| [`skiplist`](./skiplist) | Ordered key-value store using skip list |
| [`ringbuffer`](./ringbuffer) | Fixed-capacity ring buffer |
| [`linkedlist`](./linkedlist) | Generic doubly-linked list with sentinel nodes |
| [`deque`](./deque) | Double-ended queue backed by a ring buffer |
| [`interval`](./interval) | Interval tree with overlap queries |
| [`multimap`](./multimap) | One-to-many map |
| [`bitset`](./bitset) | Compact bitset with set operations and popcount |

### Concurrency & Rate Control
| Package | Description |
|---------|-------------|
| [`semaphore`](./semaphore) | Weighted counting semaphore |
| [`ratelimiter`](./ratelimiter) | Token bucket rate limiter (Allow/Reserve/Wait) |
| [`singleflight`](./singleflight) | Duplicate call suppression / cache stampede prevention |
| [`objectpool`](./objectpool) | Generic object pool with health checks |
| [`pipeline`](./pipeline) | Generic concurrent pipeline processor |

### Functional Utilities
| Package | Description |
|---------|-------------|
| [`sliceutil`](./sliceutil) | Generic slice utilities (Filter, Map, Reduce, Chunk, Zip…) |
| [`maputil`](./maputil) | Generic map utilities (Merge, Filter, GroupBy, Invert…) |

### Error Handling & Control Flow
| Package | Description |
|---------|-------------|
| [`either`](./either) | `Either[L, R]` discriminated union + `Result[T]` |
| [`retry`](./retry) | Exponential backoff retry with jitter and context support |
| [`lazy`](./lazy) | Generic lazy initialisation + `Memoize` function cache |
| [`promise`](./promise) | `Promise[T]` / Future pattern with `Then`, `All`, `Race` |

### State & System Patterns
| Package | Description |
|---------|-------------|
| [`fsm`](./fsm) | Finite state machine |
| [`circuit`](./circuit) | Circuit breaker (closed / open / half-open) |
| [`counter`](./counter) | Concurrent-safe counter |
| [`structmap`](./structmap) | Struct ↔ `map[string]any` conversion via reflection |

## Design principles

- **Zero external dependencies** — every package uses only the Go standard library
- **Generics-first** — all data structure packages use Go 1.22 generics
- **Full test coverage** — each package ships with ≥18 tests
- **GitHub Actions CI** — every package has a `build → vet → test` workflow

## License

MIT
