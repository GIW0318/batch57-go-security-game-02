# batch57-go-game-av-19 / resample_underrun_catchup

模块路径：gsb/batch57-go-game-av-19
包名：task
实现文件：resample_underrun_catchup.go
用例目录：tests/（package task，经 gsb/batch57-go-game-av-19 导入实现）

## 题面

组内一路画面在抖动后欠载，恢复时播放端把欠下的样本一次性全塞进去，出现一记明显的爆音；另一次是某一路欠载把整组推进拖停，其余几路跟着断流。请在本工程的 gsb/batch57-go-game-av-19 模块中修复组内欠载的追赶，文件名 resample_underrun_catchup.go，类型 ResampleUnderrunCatchup，核心对象是欠载差额与追赶上限。

成员从正常走到欠载，再走到追赶中，追平后回到正常，差额超过处理能力时离组重新入组；组原点始终按帧推进，不因某个成员欠载而停下；差额从累计走到递减，再到清零。欠载与追赶的样本数量都要有账，谁欠了多少、补了多少，随时能对上。

追赶要有界限：补样本是为了抹平差额，不是为了把播放端撑爆，单次能补多少有上限，剩余差额留到下一次，而不是一次补齐。追赶只动欠载成员自己的账，其他成员的余量与组原点都不受影响。

对外公开的接口至少包含以下这些，签名需保持自洽：
- func NewResampleUnderrunCatchup(cfg CatchupConfig) *ResampleUnderrunCatchup
- func (r *ResampleUnderrunCatchup) Join(streamID string) error
- func (r *ResampleUnderrunCatchup) Advance(frames int) ([]LaneTick, error)
- func (r *ResampleUnderrunCatchup) MarkUnderrun(streamID string, missing int) error
- func (r *ResampleUnderrunCatchup) Catchup(streamID string, n int) (int, error)
- func (r *ResampleUnderrunCatchup) Debt(streamID string) int
- func (r *ResampleUnderrunCatchup) Limit() int
- func (r *ResampleUnderrunCatchup) SetLimit(n int) error
- func (r *ResampleUnderrunCatchup) State(streamID string) (LaneState, error)
- func (r *ResampleUnderrunCatchup) Leave(streamID string) error
- func (r *ResampleUnderrunCatchup) Snapshot() ([]byte, error)
- func (r *ResampleUnderrunCatchup) Restore(data []byte) error
- func (r *ResampleUnderrunCatchup) Stats() CatchupStats

行为与边界要求：
1. 组推进以组原点为准：某成员欠载只标记该成员，Advance 照常推进组原点，其他成员的输出数量一点不变。
2. 欠载差额按调用时给出的缺失样本数累加到该成员已有差额上；缺失数为负返回 ErrDebtMismatch，标记与差额都不改。
3. 未登记成员返回 ErrStreamNotFound；重复 Join 返回成功且不重置该成员已有的欠载标记与差额。
4. 追赶的请求数量超过上限返回 ErrCatchupOverLimit，一个样本都不输出；恰好等于上限时允许，差额相应递减。
5. 差额大于上限时一次只追赶上限那么多，剩余差额保留而不是清零。这一条是本次爆音的直接来源，追赶量要按上限截断，不能按差额一把梭。
6. 追赶过程中再次欠载时差额继续累加，但单次追赶仍受上限约束，不允许因为再次欠载而放宽上限。这是另一个易漏边界，上限要一直生效。
7. 追赶只消耗该成员自己的差额，不改变组原点与其他成员的余量；追平后该成员回到正常。
8. 差额清零后继续调用追赶返回 ErrNotUnderrun，不再补任何样本。
9. 差额降到零以下一律拒绝并返回 ErrDebtMismatch，不允许负差额，也不允许向其他成员借样本。
10. 上限可在合法区间内调整，越界返回 ErrInvalidLimit；调低上限不影响已经累计的差额，只影响之后的单次追赶。
11. 非欠载成员调用追赶返回 ErrNotUnderrun；被标记欠载但差额为零的成员同样按未欠载处理。
12. 快照保存每个成员的欠载标记、差额与组原点；恢复后继续推进与追赶的结果与未中断时一致，损坏快照返回 ErrInvalidSnapshot。

硬约束：组原点不因单个成员欠载而停止推进；单次追赶不超过上限，超出部分留在差额里；追赶不改动其他成员与组原点；同一帧内的标记、推进与追赶要么整体生效要么都不生效；快照保存欠载标记与差额并在恢复后原样生效。

验收以 ResampleUnderrunCatchup 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
