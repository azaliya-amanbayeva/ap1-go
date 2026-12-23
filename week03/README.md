# Week 3 — Concurrency in Go
## Sequential, Channels and Mutex
```text
sequential: 325
channels:   325 <nil>
mutex:      325
all equal:  true
```
## Data Race
There were installation problems with MSYS2 UCRT64.
## Cancellation
```text
counted before stop: true
error: context canceled
all workers exited: true
```
## Explanation
The producer closes the jobs channel after sending all books. The coordinator closes the results channel after all workers finish their tasks. The mutex protects the shared counter from concurrent modifications. Workers use ctx.Done() to receive a cancellation signal and stop processing when the context is cancelled.
## A3. Benchmark
```text
A3: Benchmark
Sequential: 328942 1.9991ms
Channels: 328942 493.5685ms
Error: <nil>
Mutex: 328942 8.0026ms
Counts match: true
```
The sequential method was the fastest because it does not require synchronization. The mutex method was slower due to locking and unlocking. The channel-based method was the slowest because sending and receiving values through channels creates additional overhead. All three methods returned the same result.