---
title: "Go 的 SQLite 驱动，不用 cgo：liustack/sqlite"
description: "不用 cgo 的 Go SQLite 驱动，兼容 database/sql。并发写排队，不会无故报 database is locked，自带实时备份到 S3 或 R2。"
---

**全网最快的 cgo-free SQLite 驱动，完全兼容 Go 的 `database/sql`。自带数据实时备到 Cloudflare R2，让你的应用在单台 VPS 上也能稳定可靠。并发写按顺序排队，`database is locked` 只代表真过载，不再是运气不好。**

给数据放在 SQLite 里、又想保持纯 Go 的 Go 程序用：一个静态二进制，在哪台机器上都能交叉编译，构建和容器里都不需要 C 编译器。以前这样做要牺牲速度，现在落在后面的反而是 cgo 驱动。

## 还有什么拦着你在服务器上用 SQLite？

| 你担心的 | 实测 |
| :-- | :-- |
| `database is locked` | 256 个 goroutine 连写 30 秒，0 次 locked，mattn 269 次（[怎么做到的](/zh-CN/liustack-sqlite/docs/guides/database-is-locked)） |
| 一次只能一个写入者 | 64 个 goroutine、`synchronous=FULL`，每秒 54,149 次写，mattn 804 次（[合并提交](/zh-CN/liustack-sqlite/docs/how-it-works/group-commit)） |
| 数据只在一台机器上 | 每次提交约一秒后就在 R2 里。换台机器从旧机器停下的地方接着跑，上线删错了数据，一个调用就能拿到删之前的一份拷贝（[复制](/zh-CN/liustack-sqlite/docs/backup/replication)） |
| 后台任务得上 Redis 或 RabbitMQ | 每条消息落盘后调用才返回：64 个 goroutine 每秒发布 31,785 条，RabbitMQ 仲裁队列 17,809 条，取走 15,458 条，它是 18,976 条（[队列](/zh-CN/liustack-sqlite/docs/performance/queue-compared)） |
| PostgreSQL 更快 | 按主键读一行 3.8 µs，通过 pgx 连的 PostgreSQL 51 µs。调用返回前已落盘的写基本打平，64 个 goroutine 时每秒 48,700 次对 29,500 次（[对比](/zh-CN/liustack-sqlite/docs/performance/postgres)） |
| cgo | 不用 cgo，不用 C 编译器，按主键读一行 3.83 µs，mattn（cgo）7.36 µs（[基准测试](#基准测试)） |

数字测自 linux/amd64，AMD EPYC 7B13，4 核。剩下的就是你的业务了。

## 安装

```sh
go get github.com/liustack/sqlite
```

支持 Go 1.26.6 以及 Go 1.27 的所有补丁版本。不需要 cgo，也不用 C 编译器，`CGO_ENABLED=0` 就能构建，和普通 Go 代码一样交叉编译。

## 使用

```go
import "github.com/liustack/sqlite"

db, err := sqlite.Open("app.db")
```

`db` 就是 `database/sql` 的 `*sql.DB`，服务器上要用的设置已经选好了：

- **WAL 模式**，读和写互不等待。这个模式记在文件里，最新的提交在旁边的 `app.db-wal` 里：只拷 `app.db` 可能漏掉它们，备份请用 `VACUUM INTO` 或[内置的备份](/zh-CN/liustack-sqlite/docs/backup/replication)。转不了的文件（比如所在目录不可写）按它原来的模式打开。打开这个文件的程序必须都在同一台机器上，所以 WAL 不适合网络盘上的文件：`_pragma=journal_mode(delete)` 保留 SQLite 的回滚日志。
- **`BEGIN IMMEDIATE`**，事务先排队拿到写锁（见[并发写不再报 `database is locked`](/zh-CN/liustack-sqlite/docs/guides/database-is-locked)）。只读的事务用 `sql.TxOptions{ReadOnly: true}` 开。
- **`busy_timeout` 是 5 秒**：调用等锁超过这么久才报 `database is locked`。`_pragma=busy_timeout(10000)` 把它改成 10 秒。
- **`synchronous=FULL`**，SQLite 自己的设置：提交同步到磁盘以后调用才返回。在 macOS 上，同步不会让硬盘把缓存写出去，要它写出去用 `_pragma=fullfsync(1)`。
- **最多 128 个连接的连接池**，空闲时留着，空闲满 5 分钟才关。`database/sql` 自己只留 2 个，也不设上限，所以 goroutine 一多它就不停地关连接再开，一阵突发的请求会各开一个连接，每个带着最多 2 MB 的页缓存。

## 基准测试

每次操作的耗时，越低越好，取 6 轮的中位数。每行最好的那个，95% 置信区间和别的驱动都不重叠时才加粗。全部用 WAL、`synchronous=NORMAL`，每个驱动的设置都核对过一致。

**linux/amd64**（AMD EPYC 7B13，Go 1.27.4，提交 `1a16efb`）：

| 场景 | liustack/sqlite | [mattn](https://github.com/mattn/go-sqlite3)（cgo） | [modernc](https://gitlab.com/cznic/sqlite) | [ncruces](https://github.com/ncruces/go-sqlite3) |
| :-- | --: | --: | --: | --: |
| 插入一行 | 23.0 µs | 22.7 µs | 25.7 µs | 23.6 µs |
| 一个事务插入 1000 行 | **1.44 ms** | 1.60 ms | 2.13 ms | 1.81 ms |
| 按主键读一行 | **3.86 µs** | 7.34 µs | 9.24 µs | 7.02 µs |
| 读 10 万行 | **34.5 ms** | 82.4 ms | 76.4 ms | 54.0 ms |
| 连表加分组 | 2.84 ms | 2.83 ms | 4.77 ms | 4.75 ms |
| 查一个用户和他的 400 条评论 | **471 µs** | 859 µs | 1.10 ms | 821 µs |
| 读 100 行 200 KB 的文本 | 8.93 ms | 8.15 ms | 9.09 ms | 9.11 ms |
| 按主键读，4 线程 | **1.33 µs** | 2.03 µs | 3.44 µs | 2.05 µs |
| 8 个 goroutine 同时插入 | **9.80 µs** | 21.8 µs | 25.6 µs | 23.1 µs |
| 64 个 goroutine 同时插入 | **3.25 µs** | 22.2 µs | 28.6 µs | 27.4 µs |
| 64 个 goroutine 同时插入，`synchronous=FULL` | **28.3 µs** | 3.87 ms | 9.18 ms | 1.34 ms |
