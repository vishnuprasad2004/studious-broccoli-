# Go Profiling Lab

A hands-on experiment to understand performance engineering, memory allocation, string manipulation, benchmarking and profiling in Go.

The objective of this lab is to process 100,000 log entries using different parsing strategies, identify performance bottlenecks and progressively optimize the implementation using Go's native benchmarking and profiling tools.

## Objectives

- Learn Go through practical performance engineering.
- Understand CPU and memory profiling using `pprof`.
- Explore different string parsing techniques.
- Understand heap allocations and garbage collection overhead.
- Measure performance improvements instead of relying on assumptions.
- Explore the trade-offs between performance, correctness and flexibility.

## Log Format

The application generates 100,000 randomized log entries in the following format:

```text
2026-12-05 23:00:00 INFO: User logged in
2026-12-05 23:00:01 WARN: Resource not available
2026-12-05 23:00:02 ERROR: Database connection failed
```

Each implementation processes the logs and produces a summary containing the total number of logs and their respective severity counts.

## Implementation Strategies

| Version | Approach |
|---------|----------|
| V1 | Search the entire log using `strings.Contains()` |
| V2 | Repeated `strings.Split()` followed by substring matching |
| V3 | Single `strings.Split()` followed by a switch statement |
| V4 | Allocation-free parsing using `strings.Cut()` |
| V5 | Fixed-offset parsing using direct string slicing |

## Benchmark Results

Each benchmark operation processes 100,000 pre-generated log entries.

**Test environment**

- CPU: 13th Gen Intel Core i5-13420H
- Operating System: Windows
- Architecture: AMD64
- GOMAXPROCS: 12
- Dependencies: Go standard library

| Version | Time/op | Bytes/op | Allocations/op |
|---------|--------:|---------:|---------------:|
| V1 | 2.983 ms | 0 | 0 |
| V2 | 20.254 ms | 17,594,842 | 199,918 |
| V3 | 8.393 ms | 8,800,155 | 100,000 |
| V4 | 4.285 ms | 0 | 0 |
| V5 | 0.771 ms | 0 | 0 |

### Execution Time Comparison

```text
V1  ███                     2.983 ms
V2  ████████████████████   20.254 ms
V3  ████████                8.393 ms
V4  ████                    4.285 ms
V5  █                       0.771 ms
```

### Performance Improvements

Comparing the final fixed-offset implementation against V2:

- 26.26x execution speedup.
- 96.19% reduction in execution time.
- 100% reduction in measured heap allocations.
- Approximately 17.59 MB of cumulative heap allocations eliminated per operation.
- Approximately 129.67 million logs per second in the in-memory benchmark.

The final implementation also achieved a 3.87x speedup over the original V1 implementation.

These results represent individual benchmark measurements from the experiment, not statistically validated production performance.

## Optimization Journey

### V1: Substring Searching

The initial implementation used `strings.Contains()` to identify log severity.

Although this approach performed well and did not introduce heap allocations, it could incorrectly classify logs when severity keywords appeared inside the message.

```text
ERROR: Failed to fetch INFO configuration
```

This could incorrectly be classified as an INFO log.

### V2: Repeated String Splitting

To improve correctness, the log was split into individual fields and the severity field was extracted.

However, repeatedly calling `strings.Split()` introduced redundant computations and significant heap allocation overhead.

This implementation produced approximately 200,000 allocations per benchmark operation.

### V3: Single Split

The next implementation eliminated redundant splitting by extracting the severity once and using a switch statement.

This reduced allocation counts by approximately 50% and significantly improved execution time.

However, an intermediate slice was still allocated for every processed log.

### V4: Allocation-Free Parsing

The use of `strings.Cut()` eliminated the need to construct an intermediate slice of strings.

This approach achieved zero measured heap allocations while extracting the severity from the appropriate field.

However, it still required searching for multiple delimiters.

### V5: Fixed-Offset String Parsing

Since the generated timestamp has a predictable format, the severity begins at byte index 20.

```go
rest := log[20:]
```

Instead of splitting the entire string or searching for timestamp delimiters, the implementation accesses the severity directly.

Go's string slicing operation generally references existing string data without copying its contents.

This eliminates unnecessary delimiter searches, intermediate data structures and heap allocations.

The trade-off is that the parser depends on a fixed log format. Bounds checking is also necessary to safely