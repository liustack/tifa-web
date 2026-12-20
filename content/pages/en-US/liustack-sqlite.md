---
title: "Pure Go SQLite driver without cgo: liustack/sqlite"
description: "Pure Go SQLite driver for database/sql. Concurrent writes queue instead of failing with database is locked, and real-time backup to S3 or R2 is built in."
---

**The fastest cgo-free SQLite driver out there, fully compatible with Go's `database/sql`. Real-time backup to Cloudflare R2 built in keeps your app stable and reliable on a single VPS. Concurrent writes wait their turn, so `database is locked` means real overload, never bad luck.**

It is for Go programs that keep their data in SQLite and want to stay pure Go: one static binary, cross-compiled from any machine, no C compiler in the build or in the container. Until now that meant giving up speed. Here the cgo driver is the one that falls behind.

## What stops you from running SQLite on a server?

| The worry | Measured |
| :-- | :-- |
| `database is locked` | 256 goroutines writing for 30 s: 0 locked, mattn 269 ([how](/liustack-sqlite/docs/guides/database-is-locked)) |
| One writer at a time | 64 goroutines, `synchronous=FULL`: 54,149 writes/s, mattn 804 ([group commit](/liustack-sqlite/docs/how-it-works/group-commit)) |
| Data on one machine | Every commit is in R2 about a second later. A new machine goes on where the old one stopped, and if a deploy deletes the wrong rows, a copy from just before it is one call away ([replication](/liustack-sqlite/docs/backup/replication)) |
| Background jobs need Redis or RabbitMQ | Every message on the disk before the call returns: 64 goroutines publish 31,785 a second, a RabbitMQ quorum queue 17,809, and take 15,458 against its 18,976 ([queue](/liustack-sqlite/docs/performance/queue-compared)) |
| PostgreSQL is faster | Reading one row by key: 3.8 µs, PostgreSQL through pgx 51 µs. Writes on the disk before the call returns are about even, 48,700 a second against 29,500 with 64 goroutines ([compared](/liustack-sqlite/docs/performance/postgres)) |
| cgo | No cgo, no C compiler, and reading one row by key takes 3.83 µs, mattn (cgo) 7.36 µs ([benchmarks](#benchmarks)) |

Measured on linux/amd64, AMD EPYC 7B13, 4 cores. What is left is your app.

## Install

```sh
go get github.com/liustack/sqlite
```

Works with Go 1.26.6 and every Go 1.27 patch release. No cgo and no C compiler: it builds with `CGO_ENABLED=0` and cross-compiles like ordinary Go code.

## Use

```go
import "github.com/liustack/sqlite"

db, err := sqlite.Open("app.db")
```

`db` is a `*sql.DB` of `database/sql`, and what a server needs is already chosen:

- **WAL mode**, so readers and the writer do not wait for each other. The mode stays in the file, and the latest commits are in `app.db-wal` beside it: a copy of `app.db` alone can miss them, so back up with `VACUUM INTO` or the [backup built in](/liustack-sqlite/docs/backup/replication). A file that cannot be converted, as one in a directory that cannot be written, opens in the mode it has. Every program that opens the file must run on the same machine, so WAL is not for a file on a network disk: `_pragma=journal_mode(delete)` keeps SQLite's rollback journal.
- **`BEGIN IMMEDIATE`**, so a transaction waits its turn for the write lock (see [Concurrent writes without `database is locked`](/liustack-sqlite/docs/guides/database-is-locked)). Start a transaction that only reads with `sql.TxOptions{ReadOnly: true}`.
- **A `busy_timeout` of 5 seconds**: how long a call waits for a lock before `database is locked`. `_pragma=busy_timeout(10000)` makes it 10 s.
- **`synchronous=FULL`**, SQLite's own setting: a commit is synced to the disk before the call returns. On macOS a sync does not make the drive write out its cache, which `_pragma=fullfsync(1)` does.
- **A pool of up to 128 connections**, kept when idle and closed after 5 idle minutes. `database/sql` on its own keeps 2 and has no limit, so with more goroutines it closes and opens connections all the time, and a burst of requests opens a connection each, with a page cache of up to 2 MB each.

## Benchmarks

Time per operation, lower is better, the median of 6 runs. The best of a row is in bold when its 95% confidence interval overlaps no other driver's. WAL, `synchronous=NORMAL`, the same settings checked on every driver.

**linux/amd64** (AMD EPYC 7B13, Go 1.27.4, commit `1a16efb`):

| Workload | liustack/sqlite | [mattn](https://github.com/mattn/go-sqlite3) (cgo) | [modernc](https://gitlab.com/cznic/sqlite) | [ncruces](https://github.com/ncruces/go-sqlite3) |
| :-- | --: | --: | --: | --: |
| Insert one row | 23.0 µs | 22.7 µs | 25.7 µs | 23.6 µs |
| Insert 1000 rows in a transaction | **1.44 ms** | 1.60 ms | 2.13 ms | 1.81 ms |
| Read one row by key | **3.86 µs** | 7.34 µs | 9.24 µs | 7.02 µs |
| Read 100k rows | **34.5 ms** | 82.4 ms | 76.4 ms | 54.0 ms |
| Join and group | 2.84 ms | 2.83 ms | 4.77 ms | 4.75 ms |
| Find a user with 400 comments | **471 µs** | 859 µs | 1.10 ms | 821 µs |
| Read 100 rows of 200 KB text | 8.93 ms | 8.15 ms | 9.09 ms | 9.11 ms |
| Read by key, 4 threads | **1.33 µs** | 2.03 µs | 3.44 µs | 2.05 µs |
| Insert, 8 goroutines at once | **9.80 µs** | 21.8 µs | 25.6 µs | 23.1 µs |
| Insert, 64 goroutines at once | **3.25 µs** | 22.2 µs | 28.6 µs | 27.4 µs |
| Insert, 64 goroutines, `synchronous=FULL` | **28.3 µs** | 3.87 ms | 9.18 ms | 1.34 ms |
