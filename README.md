# batch57-go-game-dev-22 / strip_residue_window

模块路径：gsb/batch57-go-game-dev-22
包名：task
实现文件：strip_residue_window.go
用例目录：tests/（package task，经 gsb/batch57-go-game-dev-22 导入实现）

## 题面

附魔系统出了一连串怪事：玩家把一枚刻印从装备上剥离后，同附魔组的刻印立刻又能锚回同一槽位，残痕完全没拦住；而其他附魔组反倒被残痕挡在门外，提示也说不清原因；残痕还按真实时间到期，服务器停服维护一晚回来，本该还在的残痕已经消失；重复剥离一个空槽位时，竟然把刚锚上的新刻印一并清掉了。更早的一次，剥离后残痕把另一组刻印拦了整整两天，玩家反复换装都失败，只能重登碰运气。排查确认，残痕的组别判定与计时口径都反了。问题落在模块 `gsb/batch57-go-game-dev-22` 的文件 `strip_residue_window.go`，核心类型 `StripResidueWindow`，负责剥离残痕与附魔组的窗口判定。

公开入口（签名与实现文件一致）：

NewStripResidueWindow(cfg Config) *StripResidueWindow
RegisterSigil(sigilID string, band int, group string) error
Anchor(sigilID, equipID string, slot int) error
Strip(equipID string, slot int) (StripResult, error)
ResidueOf(equipID string, slot int) (Residue, error)
ResidueTicks(equipID string, slot int) int
Anchorable(equipID string, slot int, group string) (bool, error)
AdvanceTicks(n int64) error
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Config{TierTicks []int64}`；`StripResult{Stripped bool, SigilID string, ResidueTicks int64}`；`Residue{Group string, Remaining int64}`；`Stats{Anchored, Stripped, Blocked, Expired}`。槽位以装备标识加槽位号定位。

行为要求：

1. 刻印登记时带上品阶与附魔组；品阶超出配置给出的层级返回 ErrUnknownSigil，未知刻印锚定同样返回该错误。
2. 装备或槽位号未登记返回 ErrUnknownSlot；槽位已承载刻印时再锚定按受阻处理，返回 ErrResidueActive。
3. 剥离空槽位返回 ErrEmptySlot，不产生残痕，不改变任何状态；剥离成功返回被剥离的刻印与生成的残痕长度。
4. 残痕长度按刻印品阶从配置换算为逻辑 tick，品阶越高残痕越长；换算只做一次，锚定新刻印不会改写已有残痕；同一品阶的刻印剥在同一槽位，残痕长度必须一致，不因锚定先后而漂移。
5. 残痕只阻止同附魔组锚定：残痕期间锚定同组返回 ErrResidueActive，锚定其他组放行。
6. 残痕期间不同附魔组可以锚定，锚定不消耗残痕，残痕继续按自己的剩余 tick 递减，也不会被新锚定延长。
7. 重复剥离同一空槽位返回空结果，不报错，且不改动该槽位已有残痕的组与剩余 tick。
8. 计时只按逻辑 tick 推进：AdvanceTicks 增加全局 tick，残痕剩余按差值递减，推进到零立即清除；不读取真实时间。
9. AdvanceTicks 只接受非负整数，负值返回 ErrInvalidTick，零值无害；推进后 ResidueTicks 返回剩余量，已清除为零。
10. Anchorable 是只读判定，返回该槽位该组此刻能否锚定，不改变状态；ResidueOf 返回残痕的组与剩余 tick，无残痕返回零值。
11. 残痕剩余 tick 在快照中保留；恢复后 Anchorable 与 ResidueTicks 与快照时一致，非法快照返回 ErrInvalidSnapshot，重复恢复幂等，恢复后计数与推进前的值相同。
12. 锚定、剥离与恢复对同一槽位原子生效；并发操作同一槽位时不允许出现两枚刻印或残痕被覆盖。

硬约束三类：残痕只阻止同附魔组，组别判定与锚定原子生效；计时只按逻辑 tick，快照保留剩余 tick；重复剥离幂等不改残痕。

验收以 StripResidueWindow 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

在本目录执行：

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...
```
