---
title: liustack/sqlite 文档
description: liustack/sqlite 是 database/sql 用的纯 Go SQLite 驱动，不用 cgo。了解它的用处，学会打开数据库，知道接着读什么。
source: docs/start/overview.zh-CN.md
group: 开始
groupOrder: 1
order: 1
---


liustack/sqlite 是全网最快的 cgo-free SQLite 驱动，完全兼容 Go 的 `database/sql`。自带数据实时备到 Cloudflare R2，让你的应用在单台 VPS 上也能稳定可靠。并发写按顺序排队，`database is locked` 只代表真过载，不再是运气不好。

给数据放在 SQLite 里、又想保持纯 Go 的 Go 程序用：一个静态二进制，在哪台机器上都能交叉编译，构建和容器里都不需要 C 编译器。以前这样做要牺牲速度，现在落在后面的反而是 cgo 驱动。

liustack/sqlite 还在 v0.3，到 v1 之前 API 可能还会变。

## 先看一眼 {#a-first-look}

```sh
go get github.com/liustack/sqlite
```

```go
import "github.com/liustack/sqlite"

db, err := sqlite.Open("app.db")
```

`db` 是 `database/sql` 的 `*sql.DB`，服务器需要的设置已经选好了：WAL 模式、`BEGIN IMMEDIATE`、忙等待超时和一个连接池。

## 文档怎样分组 {#how-the-docs-are-organized}

- [开始](/liustack-sqlite/docs/start/principles)：驱动对程序承诺什么，以及一台带 SQLite 的服务器够不够用。
- [指南](/liustack-sqlite/docs/guides/database-is-locked)：SQLite 上的程序会遇到的事的分步说明，比如锁定错误、表结构变更、变大的 WAL 文件和来源不可信的 SQL。
- [队列与变更](/liustack-sqlite/docs/queue-and-changes/queue)：放在数据库里的消息队列、交给你的代码的表变更，以及推给浏览器的实时更新。
- [备份与复制](/liustack-sqlite/docs/backup/replication)：把数据库的实时副本保存在兼容 S3 的存储里，并从中恢复。
- [性能](/liustack-sqlite/docs/performance/benchmarks)：驱动有多快，以及它和其他驱动、PostgreSQL、消息中间件比起来怎样。
- [工作原理](/liustack-sqlite/docs/how-it-works/architecture)：驱动内部怎么工作：分层、合并提交和它保留的语句。
- [参考](/liustack-sqlite/docs/reference/stats)：驱动报告的数字是什么意思，以及代码用的是哪些 SQLite 和 Go 版本。

## 先要知道什么 {#what-you-should-know-first}

- **Go 和 `database/sql`。** 驱动就是 `database/sql` 的驱动，打开数据库、查询和用事务的方式都是你熟悉的那一套。它支持 Go 1.26.6 以及 Go 1.27 的所有补丁版本。
- **不用 cgo，也不用 C 编译器。** `CGO_ENABLED=0` 就能构建，和普通 Go 代码一样交叉编译，支持 linux、darwin、windows 的 amd64 和 arm64。在其他平台上构建会在编译时停下，错误里写明支持的平台。
- **Go 的新小版本要等核对。** Go 的补丁版本出来当天就能用。只有新的小版本会挡住构建，直到驱动对它核对完。原因和提前构建的办法见 [Go 版本](/liustack-sqlite/docs/reference/upstream#go-versions)。
- **SQLite 本身。** 一个文件，同一时刻只有一个写入者。驱动在 Go 里让程序里的写入者排队，不用你自己处理。

## 下一步 {#next-steps}

- [在生产环境跑 SQLite：这个驱动保证什么](/liustack-sqlite/docs/start/principles)：哪些可以依赖，哪些东西不拿来换速度。
- [Go 里 SQLite 报 database is locked](/liustack-sqlite/docs/guides/database-is-locked)：事务怎么写才不会碰上这个错误。
- [把 SQLite 备份到 S3 或 Cloudflare R2](/liustack-sqlite/docs/backup/replication)：数据库的一份副本，在新机器上恢复。
- [Go 里用 SQLite 做任务队列](/liustack-sqlite/docs/queue-and-changes/queue)：不用 Redis 的后台任务。
