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