# batch57-go-safety-vuln-19 / coverage_bucket_saturation

模块路径：gsb/batch57-go-safety-vuln-19
包名：task
实现文件：coverage_bucket_saturation.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-vuln-19 导入实现）

## 题面

漏洞扫描的夜间汇总里，一条几乎没人走过的异常分支突然挤进热点榜前五，开发照着它优化了一轮，压测曲线纹丝不动；把覆盖数据导出来再看，这个桶的计数比邻近的桶少了一大截，明显被高位截断过。真正的原因在覆盖桶本身：命中次数到顶以后又绕回了小数字，按数值排序时冷门路径反而显得被反复点爆。现场同时导出了两份数据，同一个桶在两份里数值差出一位，问题只在计数接近上限的桶上出现。问题落在模块 `gsb/batch57-go-safety-vuln-19` 的文件 `coverage_bucket_saturation.go`，包名 `task`，核心类型 `CoverageBucketSaturation`，负责覆盖桶的散列落桶、计数、热点判定与代次重置。

公开入口（签名与实现文件一致）：

NewCoverageBucketSaturation(bucketCount, maxCount int) (*CoverageBucketSaturation, error)
Hit(edge string) (int, error)
Count(edge string) (int, bool)
Hot(edge string, threshold int) (bool, error)
Reset() (int, error)
Generation() int
Buckets() []int
Seeds() []string
Validate() error
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Snapshot{BucketCount, MaxCount, Generation, Counts, Saturated, Seeds}`；`Stats{Hits, Hot, Saturated, Generation}`。

行为要求：

1. 构造校验：桶数小于等于零或超出允许范围报 ErrBucketRange，计数上限小于等于零报 ErrMaxCountRange，失败时不产生可用实例。
2. Hit 按边号散列落桶并返回该桶当前计数；空边号报 ErrEmptyEdge，且不改变任何桶的计数与种子表。
3. 同一代次内计数单调不减：任意两次 Hit 之间 Count 不下降，达到上限后饱和保持，不回绕、不继续增长，长期运行后数值保持平稳，不会突然归零。
4. Hot 用饱和后的计数与阈值比较，计数等于阈值即判为热点；饱和桶恒为热点，阈值小于等于零报 ErrBucketRange。
5. 计数正好等于上限时桶仍可继续命中，Hit 返回上限值而不是零，也不触发回绕。
6. Reset 整体切换代次：切换后旧代次上的 Hit 报 ErrStaleGeneration 且不写任何桶；新代次从零开始计数。
7. Reset 与 Hit 并发时只允许一种结果，要么命中完整落在旧代次，要么整体落在新代次，不得半新半旧；同一时刻只允许一个 Reset，冲突报 ErrResetBusy。
8. 溢出不得改变桶的命中顺序：同一组边按相同顺序命中后，Buckets 的桶序与 Seeds 的边序都稳定可复现。
9. Generation 返回当前代次号，单调递增不回退；快照恢复后代次号不得倒退到更小值。
10. Buckets 返回桶计数的拷贝，调用方改值不影响内部状态；Seeds 返回按边号排序的去重列表。
11. Validate 校验桶数、上限与代次一致性，配置异常返回对应错误码且不修改状态；Stats 给出命中总数、热点数、饱和桶数与当前代次。
12. 快照保存代次、各桶计数、饱和标记与种子表，恢复后逐桶一致，非法快照报 ErrInvalidSnapshot，重复恢复幂等；每次重置写入一条审计记录，记录旧代次、新代次与桶数。

硬约束三类：计数饱和不回绕，上限之上保持定值；同一代次内计数单调、桶序与边序确定；重置整体切换代次并对并发命中原子生效，快照恢复后逐桶一致。

验收以 CoverageBucketSaturation 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
