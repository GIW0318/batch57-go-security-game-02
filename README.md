# batch57-go-game-dev-19 / critical_slot_availability

模块路径：gsb/batch57-go-game-dev-19
包名：task
实现文件：critical_slot_availability.go
用例目录：tests/（package task，经 gsb/batch57-go-game-dev-19 导入实现）

## 题面

装备装配环节反馈了一件怪事：一件只在装饰槽上裂了口的装备被整件判成不可用，玩家连承重件都换不上；反过来，承重槽已经修回可修复区间，可用状态却迟迟不恢复，非得重进一次场景。请在本工程的 gsb/batch57-go-game-dev-19 模块中修复整件可用性判定，文件名 critical_slot_availability.go，类型 CriticalSlotAvailability，核心对象是关键槽标记与整件可用性。

槽位从完好走到可修复，再到断裂；关键槽从未标记走到已标记；装备从可用走到降档可用，再到不可用，修回可修复区间后回到可用；可用性只有待重算与已重算两种状态。磨损、修理、换件之后必须把全部槽位重新过一遍再给结论，不能拿某个槽位上一次的判断当答案。

装配线要的是账目清楚：任何一件装备任何时刻都要能回答三件事，可用还是不可用、属性系数到了哪一档、每个槽位处在什么状态，三者对不上就说明重算漏了路径。不可用装备也不能变成死物，拆换部件照常，只是不能参与后续装配。

对外公开的接口至少包含以下这些，签名需保持自洽：
- func NewCriticalSlotAvailability(cfg AvailabilityConfig) *CriticalSlotAvailability
- func (c *CriticalSlotAvailability) MarkCritical(equipID, slot string) error
- func (c *CriticalSlotAvailability) UnmarkCritical(equipID, slot string) error
- func (c *CriticalSlotAvailability) Impact(equipID, slot string, amount int) error
- func (c *CriticalSlotAvailability) Judge(equipID, slot string) SlotState
- func (c *CriticalSlotAvailability) Repair(equipID, slot string) error
- func (c *CriticalSlotAvailability) SwapIn(equipID, slot string, intact bool) error
- func (c *CriticalSlotAvailability) Availability(equipID string) bool
- func (c *CriticalSlotAvailability) AttributeFactor(equipID string) float64
- func (c *CriticalSlotAvailability) Assemble(equipID string) error
- func (c *CriticalSlotAvailability) Snapshot() ([]byte, error)
- func (c *CriticalSlotAvailability) Restore(data []byte) error
- func (c *CriticalSlotAvailability) Stats() AvailabilityStats

行为与边界要求：
1. 未登记的装备返回 ErrUnknownEquip，未登记的槽位返回 ErrUnknownSlot，两种情况都不改动任何状态。
2. 磨损量非正视为无效输入，返回成功但不改变槽位状态，也不触发重算。
3. 只有被标记为关键的槽位断裂才使整件不可用；对非关键槽调用取消标记返回 ErrSlotNotCritical，标记保持原样。
4. 关键槽断裂后整件不可用，但该槽不影响属性系数；其他槽位仍可单独修理与换件。
5. 非关键槽断裂只把整件属性系数降一档，可用性仍为可用；每多断一个再降一档，降到配置下限后不再降。这一侧是本次故障里最易漏掉的一半，必须与关键槽判定分开。
6. 关键槽修回可修复区间或完好时，可用性立即恢复；停在可修复与断裂的分界点上按可修复处理。
7. 换入完好的关键件后可用性立即恢复，不需要额外调用一次判定；换入断裂件则整件当场转为不可用。这一条同样易漏，不能并进修理路径。
8. 关键槽标记在换件后保持：换掉一个关键槽的部件，该槽仍是关键槽，不会因为换件退回非关键。
9. 不可用装备仍可拆换部件，换件照常生效；但 Assemble 返回 ErrItemUnavailable，装配请求不得因槽位可换而放行。
10. 一个关键槽都没有的装备永不因槽位断裂而不可用；对这类装备做要求关键槽的操作返回 ErrNoCriticalSlot。
11. 可用性每次由全部槽位整件重算，读不到单槽留下的旧结论；一次磨损要么槽位与可用性同时生效，要么都不生效。
12. 快照保存每个槽位状态、关键标记、属性系数档位与可用性；恢复后继续磨损、修理、换件结果与未中断时一致，快照损坏返回 ErrInvalidSnapshot。

硬约束：可用性只能整件重算，不得读单槽缓存；关键槽标记在换件后保持；不可用装备可拆换但不可装配；可用性与属性系数随快照保存并在恢复后原样生效。

验收以 CriticalSlotAvailability 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

在模块根目录执行：

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```

`go test ./...` 只跑 tests/ 下的 15 条用例；失败时用 `-v` 查看逐条明细。
