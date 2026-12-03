# batch57-go-game-other-20 / tutorial_hint_state

模块路径：gsb/batch57-go-game-other-20
包名：task
实现文件：tutorial_hint_state.go
用例目录：tests/（package task，经 gsb/batch57-go-game-other-20 导入实现）

## 题面

单机教学关卡重开时，提示系统从存档恢复：正在展示的那条提示消失了，待展示的顺序也乱了；再载入一份字段不全的存档，旧状态被改掉一半，冷却到期刻还被按系统时间重新算了一遍，玩家刚看完的提示又冒了出来。问题落在模块 `gsb/batch57-go-game-other-20` 的文件 `tutorial_hint_state.go`，包名 `task`，核心类型 `TutorialHintState`，负责教学提示状态的快照与重启恢复。

公开入口（签名与实现文件一致）：

NewTutorialHintState(maxHints int) *TutorialHintState
Register(id string) error
MarkShown(id string) error
Suppress(id string) error
Dismiss(id, context string, tick, cooldown int) error
Show(id string) error
Offer(id string) error
Visible() string
PendingOrder() []string
Evaluate(state State) error
Snapshot() (HintState, error) 与 Restore(HintState) error
Stats() Stats

视图：`State` 是只读的玩家进度视图；`HintState` 含每条编号的已展示标记、永久抑制、按上下文的冷却到期刻、当前展示与待展示顺序、版本；`Stats{Registered, Shown, Suppressed, Pending, Active}`。编号与顺序切片只读。

行为要求：

1. Register 登记提示编号，重复登记幂等；登记数达到上限后再登记报 ErrHintLimit，空编号报 ErrHintUnknown。
2. MarkShown 标记一次性提示已展示，重复标记幂等；未知编号报 ErrHintUnknown，已展示的提示不再进入待展示。
3. Suppress 永久抑制一条提示，抑制优先于展示，抑制后不再进入待展示；未知编号报 ErrHintUnknown。
4. Dismiss 在给定上下文登记冷却到期刻，到期刻等于传入的刻加冷却时长，全程只认传入的刻而不读系统时间；冷却时长为负或上下文未知报 ErrHintUnknown。
5. Show 把提示置为当前展示，已在展示时幂等；被抑制、未登记或冷却未到期的提示不允许展示，报 ErrStateInvalid。
6. Offer 把提示加到待展示尾部，重复加入幂等，被抑制、未登记或冷却未到期的提示不允许加入，报 ErrStateInvalid；PendingOrder 按登记顺序给出待展示编号，当前展示的那条不在其中；返回切片只读，调用方改动不影响内部状态。
7. Evaluate 按玩家状态挑出满足条件的提示进入待展示，已在待展示的不重复加入也不重排；不再满足条件的从待展示移除，当前展示不受影响。
8. 快照保存每条的已展示标记、永久抑制、按上下文的冷却到期刻、当前展示与待展示顺序，字段缺一不可；版本不符报 ErrStateVersion，空快照报 ErrInvalidSnapshot，其余缺字段或越界报 ErrStateInvalid。
9. Restore 是整份替换：任一字段非法则整份拒绝，旧状态一点都不变；恢复成功后当前展示与待展示顺序必须与快照一致。
10. 恢复不重新求值，也不按系统时间重算冷却；下一次 Evaluate 才按玩家状态清理不满足的待展示项。
11. 快照里出现当前未登记的编号时，该编号保留在非活动区，不参与展示、不进待展示，也不计入登记上限。
12. 恢复时已移除的提示编号直接丢弃，不进入非活动区；快照生成与恢复互斥，恢复期间不接受新的展示状态变化，并发调用对同一状态原子生效。

硬约束三类：快照字段齐全、恢复整份替换，非法快照整份拒绝且旧状态不变；冷却按传入的刻计算，不读系统时间；未知编号保留在非活动区、已移除编号丢弃，登记受上限约束。

验收以 TutorialHintState 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
