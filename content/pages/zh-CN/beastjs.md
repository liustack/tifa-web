---
title: "beastjs：纯 Go 的 JavaScript 引擎"
description: "纯 Go 的 JavaScript 引擎：在 Go 服务里运行 JavaScript、渲染 React，一个静态二进制，不用 cgo，也不用 Node。"
---

**渲染 React 最快的纯 Go JS 引擎。**

你的 Go 服务自己渲染 React 页面：同样的代码比 C 版 QuickJS 还快，一个静态二进制，不用 cgo，旁边也不用跑 Node。

给需要在 Go 程序里跑 JavaScript 的场景用，比如在服务端渲染 React。引擎支持 ES2023（模块、异步生成器、Proxy、BigInt），`Intl` 覆盖 Chromium 的全部语言，还有 `Temporal`，两者都是内置的。它为 [tifa](/zh-CN) 而做，tifa 是一个渲染 React 页面的 Go 框架。

它是引擎，不是 Node：没有 `require`、`fs`、`process`。npm 上的代码按浏览器的方式打包后就能原样运行，React 就是这样。

## 有多快

tifa 几个应用的服务端代码渲染一次的 CPU 时间，跑在一个核上，以 liustack/beastjs 为 1（越小越快）：

| 引擎 | 纯 Go | React bench 页面 | MUI 页面 | 商店页面 |
| :-- | :-: | --: | --: | --: |
| **liustack/beastjs** | 是 | **1.00** | **1.00** | **1.00** |
| liustack/beastjs，用 polyfill | 是 | 1.03 | 1.71 | 1.62 |
| moejs | 是 | 1.52 | 1.52 | 1.99 |
| go-quickjs | 是 | 2.31 | 2.12 | 3.11 |
| C QuickJS 2026-06-04 | 否，C | 2.06 | 3.63 | 2.59 |
| Hermes V1 | 否，C++ | 1.08 | 1.90 | 1.86 |
| Node 26 `--jitless` | 否，C++ | 0.99 | 1.11 | 0.90 |

[基准测试](/zh-CN/beastjs/docs/reference/benchmarks)里有两张完整的表、每个引擎跑的是什么，以及怎么重跑一遍。

## 安装

```sh
go get github.com/liustack/beastjs
```

支持 Go 1.26.6 到 Go 1.27 的所有补丁版本，每个补丁版本都实际跑过测试，新补丁每天核对。不需要 cgo，也不用 C 编译器，`CGO_ENABLED=0` 就能构建，和普通 Go 代码一样交叉编译。

## 第一个 VM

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

	// 一个调用在它的 ctx 结束、跑满 10 秒或用到 128 MiB 时结束，后两个用 Options.Timeout 和 Options.MemoryLimit 改
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()
	_, err = vm.Eval(ctx, `try { for (;;) {} } catch (e) { 'caught' }`)
	if errors.Is(err, context.DeadlineExceeded) {
		fmt.Println("timed out, and no catch saw it")
	}
}
```

一个 VM 同一时间只跑一个调用：每个 goroutine 一个，或者用池。一个调用还在跑时，另一个 goroutine 再调用会 panic，panic 的话会说明原因。每个 VM 都带 `Intl`、`Temporal`、`URL` 和 `URLSearchParams`，脚本第一次用到时才建。它们内嵌了 tz 2026e，不需要主机的 zoneinfo。用构建标签 `beastjs_nointl` 构建时，二进制里不含 `Intl` 和 `Temporal`。

## 用了以后有什么不同

- **限额一到，调用就结束。** 新建的 VM 默认一次调用跑满 10 秒或用到 128 MiB 就停，除非你另设上限。脚本超过 eval 超时或内存上限就停在那里，不管它怎么 catch：页面里的 `catch`、`finally`、promise 回调和 Go 函数都不会再跑。`*Error` 会说明是超时还是内存。交给 VM 的 Go 函数 panic 了，panic 会回到你自己的 Go 代码，内存耗尽的 VM 也照样能关掉，不漏内存。
- **每台机器上页面都一样。** 每个 VM 里脚本的本地时间都是 UTC，不用给整个进程设 `TZ`。`Intl` 支持 Chromium 有的所有语言，在约 75,000 个表达式上和 Chromium 156 对过结果。用标签 `beastjs_nointl` 构建的程序收到语言环境或选项时抛 `TypeError`，不会不声不响地忽略它们、按自己的格式给结果。
- **字符串完整到达。** 从 JavaScript 拿到的 Go 字符串一定是合法的 UTF-8，带非法字节的 Go 字符串到了 JavaScript 里，读法和 Go 自己解码时一样。
- **比 C 还快，不要 C。** 同样的页面比 C 版 QuickJS 渲染得快，虽然它跑的是 Go 汇编（见[上面的表](#有多快)）。多个 VM 在多个核上也不会等同一把锁。
