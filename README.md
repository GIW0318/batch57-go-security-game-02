# batch57-go-game-render-20 / format_transfer_capability

模块路径：gsb/batch57-go-game-render-20
包名：task
实现文件：format_transfer_capability.go
用例目录：tests/（package task，经 gsb/batch57-go-game-render-20 导入实现）

## 题面

离线回放工具导出捕获帧时，把其中一帧从一种表面格式拷到另一种，图形驱动直接回了一句不支持，整段导出停在半截，缓冲里留下空白帧；临时加了一次中转，画面又出现色偏，说明中途发生了没人声明的隐式转换。问题落在模块 `gsb/batch57-go-game-render-20` 的文件 `format_transfer_capability.go`，包名 `task`，核心类型 `FormatTransferCapability`，负责登记格式之间的传输能力并求出最短合法路径。

公开入口（签名与实现文件一致）：

NewFormatTransferCapability() *FormatTransferCapability
RegisterFormat(name string, compressed bool) error
RegisterPair(src, dst string, ops ...Op) error
RegisterResolve(format string) error
RegisterMipGen(format string) error
Plan(src, dst string, usage Usage) (*Plan, error)
Steps(p *Plan) []Step
Validate(p *Plan) error
Intermediate(p *Plan) (string, bool)
Explain(p *Plan) string
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Op` 取拷贝、解析、重新渲染、mip 生成与屏障五个值；`Usage` 取渲染附件、采样与清屏三个值；`Step{Src, Dst, Op}`；`Plan{Src, Dst, Usage, Steps}`；`Snapshot` 含格式表、格式对步集合、解析集合、mip 集合与代次；`Stats{Formats, Pairs, Plans, NoPath}`。计划与步骤切片只读。

行为要求：

1. 构造后逐个登记格式：名字为空或同一名字重复登记报 ErrUnknownFormat；压缩标记决定该格式能否直接参与 mip 生成，登记后不可改。
2. RegisterPair 登记一条格式对上的可用步；源或目标尚未登记报 ErrUnknownFormat；同一格式对重复登记按覆盖处理，覆盖后的步集合立即生效。
3. RegisterResolve 与 RegisterMipGen 分别登记可被解析、可生成 mip 的格式；对未登记格式执行对应步报 ErrOpUnsupported。
4. Plan 按源、目标与用途求路径：先找直接拷贝；没有直接步时找恰好一个中转格式的两步路径；仍无路径且源格式可重新渲染时给重新渲染路径；三者都不成立报 ErrNoPath。
5. 同一对格式同时存在直接路径与两步路径时一律选直接路径；多个候选两步路径长度相同，按中转格式名的字典序取最小，结果确定且可复现。
6. 压缩格式到非压缩格式的请求只能走重新渲染；把它当作可直接拷贝，或用中间的非压缩格式拼两步，都报 ErrNoPath。
7. 每一步执行前都按登记表显式校验：步的源、目标与操作必须与登记表一致，未登记的相邻关系报 ErrImplicitConversion，不允许靠名字相近推断。
8. 同格式从渲染附件用途切到采样用途时，只有登记过屏障步才能成立；未登记屏障步的请求报 ErrOpUnsupported，不能一律按直接拷贝放行。
9. Steps 返回路径的步骤切片，Validate 校验每一步首尾相接、每一步都已登记、最后一步落在目标格式，任何一处不符报 ErrInvalidPlan；空路径同样报这个错。
10. Intermediate 返回路径里唯一的中转格式与是否存在；直接路径与重新渲染路径都没有中转格式。Explain 给出可读的路径说明，不包含实现细节。
11. RegisterMipGen 只对非压缩格式生效，在压缩格式上登记 mip 生成报 ErrOpUnsupported；对未登记格式请求 mip 同样报这个错，不静默跳过。
12. 快照保存格式表、格式对步集合、解析与 mip 集合、路径计数；恢复后查询与计数一致，缺字段或代次不符报 ErrInvalidSnapshot，重复恢复幂等；登记、求解与恢复整体原子，并发求解看到的是同一份登记表。

硬约束三类：每一步显式校验、禁止隐式转换；路径最短且结果确定，无路径时明确报错；快照保存完整登记表、恢复幂等，登记与求解在并发下原子。

验收以 FormatTransferCapability 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
