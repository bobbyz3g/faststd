# faststd

**faststd** 为 Go 标准库的常用操作提供兼容实现。目前提供 [`strings.Index`](strings/strings.go)，在保持字节偏移语义的前提下，按文本长度、模式长度、候选密度和 CPU 能力选择查找路径。

[设计与实现](docs/design.md) · [性能与帕累托分析](docs/performance.md) · [逐项数据](docs/benchmarks/bench.csv) · [运行基准](docs/benchmarks/run.ps1)

## 使用

需要 Go 1.27 或更高版本。安装当前主分支的 `strings` 包。

```sh
go get github.com/bobbyz3g/faststd/strings@main
```

```go
package main

import (
    "fmt"

    faststrings "github.com/bobbyz3g/faststd/strings"
)

func main() {
    fmt.Println(faststrings.Index("你好，Go", "Go")) // 9
    fmt.Println(faststrings.Index("abababa", "aba")) // 0
    fmt.Println(faststrings.Index("abc", "z"))       // -1
}
```

`Index(s, substr string) int` 返回第一次匹配的**字节偏移**。空模式返回 0，未命中返回 −1。可搜索任意字节，包括 NUL 和无效 UTF-8。可与标准库 `strings` 同时导入。

## 在哪些输入上收益明显

在 Windows/amd64、i5-13420H、AVX2、Go 1.27.5 上，每项测试 12 轮。对照 Go `strings.Index`，53 组的中位耗时均更低，等权几何平均加速 **6.03×**。两种实现均为 **0 B/op，0 allocs/op**。

| 场景 | 标准库 ns/op | faststd ns/op | 加速比 |
| --- | ---: | ---: | ---: |
| 短 URL 查找 | 6.223 | 5.957 | 1.045× |
| 48 字节源码混合查询 | 12.585 | 5.8325 | 2.158× |
| 64 KiB 日志中查找不存在的状态码 | 24,244.5 | 1,563 | 15.512× |
| 1 MiB 二进制文本查找 4 KiB 模式 | 72,834.5 | 2,841.5 | 25.632× |

![帕累托图。原始 45 组中最小加速比为 1.045 倍，补充 8 组中为 1.135 倍。](docs/assets/pareto.svg)

图中菱形代表各场景的中位耗时之比，空心圆代表单轮结果。53 组同时领先仅出现在 12 轮中的 1 轮。这里的帕累托支配限定于这批样本的中位耗时与堆分配，其他机器和输入需要重新测量。[查看全部 53 组及复测结果](docs/performance.md)

## 代码结构

| 位置 | 职责 |
| --- | --- |
| [strings](strings) | 公开接口、使用示例、标准库对照与基准测试 |
| [internal/bytealg](internal/bytealg) | 首候选验证、双位置过滤、位表跳跃、Two-Way 及 CPU 分派 |
| [docs](docs) | 设计、性能报告、原始数据、图表生成工具 |

V2 在支持 AVX2 的 amd64 上使用汇编。其他架构使用通用 Go 路径。`-tags=purego` 可以关闭本库汇编，无需 cgo。算法最坏时间为 `O(n+m)`，额外空间为 `O(1)`，其中 `n` 和 `m` 为文本与模式的字节数。

## 验证

```sh
go test ./...
go test -tags=purego ./...
go vet ./...
go test -run '^$' -bench '^Benchmark(Index|Corpus|Extra)$' -benchmem -cpu=1 ./strings
```

基准依赖本机 Go 源码树构造混合查询。查看[完整复现步骤](docs/performance.md#复现)以运行竞态检测、模糊测试、交替顺序的计时和图表生成。
