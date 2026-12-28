# Loan Desk

Adilet Zhaksylyk

Advanced Programming 1, Assignment 2

## How to run

Use Go 1.26 or later. Run these commands from the repository root.

```sh
go run -race ./exercises/a1
go run -race ./exercises/a2
go run -race ./exercises/a3
go run -race ./exercises/a4
go run -race ./exercises/a5
go run -race ./exercises/a6

go run ./cmd/loandesk
go run ./cmd/loandesk -file books.csv -workers 8 -members 5

go test -race -count=10 ./...
go vet ./...
gofmt -l .
```

Output of `go run ./cmd/loandesk`

```text
Loaded 12 books from books.csv
Records 12
Sequential 7
Channel 7
Mutex 7
Every ID seen once: true
Cancelled run stopped
Members 3 tried 12 books each
Borrowed 7, rejected 29
Available after simulation 0
Available after returns 7
```

## Part A

**A1.** Each goroutine writes to a different element of `fees`. The slice stays the same size, and `main` reads it only after `wg.Wait()`, so no mutex is needed.

**A2.** One goroutine sends the six IDs in order, and each send waits for a receiver. With two workers, the second worker can finish its book before the first one sends its result.

**A3.** When I moved `ids <- 0` above the receive, the send blocked because 42 and 7 already occupied both slots. The only goroutine that could receive a value is stuck on that send.

```text
fatal error: all goroutines are asleep - deadlock!
```

**A4.** Checking `id == 0` before printing gives only 42 and 7. Only `ok == false` signals the end, so stopping at the valid ID 0 skips 0, 18, 23 and 51 and leaves the sender blocked on 18.

**A5.** After `close(done)`, both cases can be ready if `main` is receiving, so `select` may choose another send. Draining the channel lets `main` wait for the producer to close it before printing `producer stopped`.

**A6.** The unsafe counter printed 12088, 20000, 20000, 17299 and 20000 in five runs, so a correct total in one run proves little. If both workers read 10 before either writes, both write 11 and one increment is lost.

First three lines from running the unsafe version with `go run -race`

```text
==================
WARNING: DATA RACE
Read at 0x00c00010e088 by goroutine 9:
```

## Design questions

**1. Who closes the channels?**

`feed` closes `jobs` because it is the only sender. The coordinator in `Run` waits for the producer and all workers before closing `results`. A worker that closes it early could cause another worker to panic on a send. In `Simulate`, a separate coordinator waits for all members before closing the outcomes channel.

**2. What if only the producer checks `done`?**

A worker could get stuck sending a result after the caller stops reading. The coordinator would wait forever and `results` would stay open.

**3. Why skip the cancelled count?**

The command cancels after one result. Other workers may still send results while the channel drains, so the partial count can vary and cannot tell us how many books are available in the whole catalog.

**4. What does the registry mutex protect?**

It protects the `loans` map, which stores each borrowed book's ID and holder. If two members could check availability before either recorded the loan, both could claim the same book. Holding one lock across both steps prevents that.

**5. What changes if book 7 has zero loan days?**

With one more available book, I expected all three counts to rise to 8. Three members still make 36 attempts, so 8 should succeed and 28 should fail.

I changed book 7 in a copy of `books.csv` and ran the command with `-workers 1` and `-workers 8`. Both runs produced the same output. These were the only lines that changed from the original run.

```text
Sequential 8
Channel 8
Mutex 8
Borrowed 8, rejected 28
Available after returns 8
```

Availability after the simulation stayed at 0 because members borrowed all eight available books. With eight workers, the work is split across more goroutines and results can arrive in a different order. The member who gets a particular book can also vary between runs, but the command prints only totals.
