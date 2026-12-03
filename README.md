# batch57-go-game-dev-20 / wear_generation_guard

模块路径：gsb/batch57-go-game-dev-20
包名：task
实现文件：wear_generation_guard.go
用例目录：tests/（package task，经 gsb/batch57-go-game-dev-20 导入实现）

## 题面

维护组的复现单里写得很清楚：武器换件之后，几发早在换件前就结算完的冲击回执又把磨损记到了新部件上，新部件第一场战斗就显示严重磨损；把存档读回来一看，备件区整格变空，已拆下的部件凭空消失；结算面板的磨损总量还把三代之前的数值一起加了进来，数字对不上任何一次实际战斗。同样的现象在防具和挂件上都能复现，换件次数越多，磨损数值错得越离谱。问题落在模块 `gsb/batch57-go-game-dev-20` 的文件 `wear_generation_guard.go`，包名 `task`，核心类型 `WearGenerationGuard`，负责装备磨损代次的推进、冲击凭据的签发与快照恢复。

公开入口（签名与实现文件一致）：

NewWearGenerationGuard(cfg Config) (*WearGenerationGuard, error)
Advance(equipID string) (int, error)
Generation(equipID string) (int, error)
IssueWarrant(equipID, impactID string) (Warrant, error)
Impact(w Warrant, slot string, amount int) error
WearOf(equipID, slot string) (int, error)
SpareParts(equipID string) ([]SparePart, error)
Availability(equipID string) (bool, error)
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Warrant{EquipID, ImpactID, Generation}`；`SparePart{Slot, Wear, Failed}`；`Snapshot{Equips, Warrants}`；`Stats{Impacts, Rejected, Wear, Generation}`。

行为要求：

1. 装备登记与查询：未知装备在 Generation、WearOf、SpareParts 与 Availability 上一律报 ErrUnknownEquip。
2. Advance 每次修理或换件把代次加一，代次单调递增；到达上限再推进报 ErrGenerationOverflow，代次保持原值。
3. IssueWarrant 按装备当前代次签发冲击凭据并登记编号，未知装备报 ErrUnknownEquip；同一编号重复签发返回同一凭据，不重复登记。
4. Impact 只接受当前代次签发的凭据：代次落后报 ErrStaleGeneration 且不写任何槽位，未知凭据报 ErrUnknownWarrant。
5. 旧代次回执在换件后必须被拒绝，即使编号曾经合法签发过，也报 ErrStaleGeneration，且对应槽位磨损保持不变。
6. 磨损按槽位累计，单槽有磨损上限，达到上限后冲击仍被受理但数值保持上限，不回退也不报错，同一槽位连续冲击按顺序逐笔记账。
7. SpareParts 返回备件区各槽的磨损与失效模式：低于阈值记为正常，达到阈值记为失效；已拆下的部件保留原磨损与失效模式。
8. 快照保存各装备代次、各槽磨损、失效模式、备件区与已登记凭据编号，恢复后逐项一致，非法快照报 ErrInvalidSnapshot，重复恢复幂等。
9. 快照恢复后备件区部件仍带原磨损，不得归零，也不得按当前代次重算。
10. 统计只累计当前代次的磨损总量，不得把跨代次数值相加；代次推进后统计基数从零重算，面板数值与当前代次逐槽合计一致。
11. Impact 与 Advance 对同一装备原子生效：并发时要么冲击整体落在旧代次被拒绝，要么完整落进新代次，不得出现半笔磨损，并发下不得重复签发凭据。
12. Availability 按失效模式判定：任一主槽失效即不可用；仅备件区部件失效不影响主槽判定，备件区整体失效也不阻断主槽的可用判定。

硬约束三类：代次单调递增，任何入口不得回退；旧代次冲击整体拒绝且不写槽位；快照恢复后代次、各槽磨损与备件区逐项一致。

验收以 WearGenerationGuard 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

在本目录执行：

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./...
```
