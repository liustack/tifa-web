---
title: "Pure Go JavaScript engine for React SSR: beastjs"
description: "A pure Go JavaScript engine: run JavaScript and render React inside your Go server, in one static binary with no cgo and no Node process."
---

**The fastest pure Go JavaScript engine for rendering React.**

Your Go server renders React pages itself, faster than C QuickJS on the same code, in one static binary with no cgo and no Node process beside it.

It is for Go programs that need to run JavaScript, such as rendering React on the server. The engine runs ES2023 with modules, async generators, proxies, BigInt, and `Intl` in every Chromium locale and `Temporal`, both built in. It is built for [tifa](/), a Go framework for React pages.

It is an engine, not Node: there is no `require`, `fs` or `process`. Code from npm runs unchanged once it is bundled as for a browser, as React is.

## How fast

CPU time of one render of the server bundles of tifa's apps, on one core, as a multiple of liustack/beastjs (lower is faster):

| Engine | Pure Go | React bench pages | MUI pages | Shop pages |
| :-- | :-: | --: | --: | --: |
| **liustack/beastjs** | yes | **1.00** | **1.00** | **1.00** |
| liustack/beastjs, on polyfills | yes | 1.03 | 1.71 | 1.62 |
| moejs | yes | 1.52 | 1.52 | 1.99 |
| go-quickjs | yes | 2.31 | 2.12 | 3.11 |
| C QuickJS 2026-06-04 | no, C | 2.06 | 3.63 | 2.59 |
| Hermes V1 | no, C++ | 1.08 | 1.90 | 1.86 |
| Node 26 `--jitless` | no, C++ | 0.99 | 1.11 | 0.90 |

[Benchmarks](/beastjs/docs/reference/benchmarks) has both tables in full, what each engine was given to run, and how to run it all again.

## Install

```sh
go get github.com/liustack/beastjs
```

Supports Go 1.26.6 through all Go 1.27 patch releases, with every patch release tested and new patches checked daily. No cgo and no C compiler: it builds with `CGO_ENABLED=0` and cross-compiles like ordinary Go code.

## A first VM

```go
package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/liustack/beastjs"
)

func main() {
	vm, err := beastjs.NewVM(nil)
	if err != nil {
		panic(err)
	}
	defer vm.Close()

	ctx := context.Background()
	v, err := vm.Eval(ctx, `new Date(0).toLocaleString('zh-CN', {timeZone: 'Asia/Shanghai'})`)
	fmt.Println(v, err) // 1970/1/1 08:00:00 <nil>

	// A call ends with its ctx, or after 10 s or at 128 MiB: Options.Timeout and Options.MemoryLimit change those.
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_, err = vm.Eval(ctx, `try { for (;;) {} } catch (e) { 'caught' }`)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("timed out, and no catch saw it")
	}
}
```

A VM runs one call at a time: give each goroutine its own, or keep a pool. A call from a second goroutine while one runs panics with a message that says so. Every VM has `Intl`, `Temporal`, `URL` and `URLSearchParams`, made the first time a script uses them. They use embedded tz 2026e, so they need no host zoneinfo, and the tag `beastjs_nointl` leaves `Intl` and `Temporal` out of the binary.

## What changes for you

- **A limit ends the call.** A new VM stops a call after 10 seconds or at 128 MiB unless you set other limits. A script that runs past its eval timeout or its memory limit stops there, whatever it catches: no `catch`, `finally`, promise handler or Go function of the page gets to run on. `*Error` says whether it was a timeout or memory. A panic in a Go function you gave the VM comes back to your Go code, and a VM that ran out of memory still closes without a leak.
- **The same page on every machine.** A script's local time is UTC in every VM, without setting `TZ` for the whole process. `Intl` formats in every locale Chromium has, compared with Chromium 156 on about 75,000 expressions. A build with the tag `beastjs_nointl` throws a `TypeError` for a locale or options, rather than ignore them and answer in its own format.
- **Strings arrive whole.** A Go string from JavaScript is always valid UTF-8, and a Go string with invalid bytes reads in JavaScript as Go itself decodes it.
- **Faster than C, without C.** It renders faster than C QuickJS on the same pages, even though it runs as Go assembly (see [the table above](#how-fast)). Several VMs on several cores do not wait on one lock.
