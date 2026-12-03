# batch57-go-safety-vuln-20 / fuzz_schedule_snapshot

模块路径：gsb/batch57-go-safety-vuln-20
包名：task
实现文件：fuzz_schedule_snapshot.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-vuln-20 导入实现）

## 题面

离线复现工具跑到一半断电，第二天从存档恢复调度状态，种子能量和覆盖代次对不上，挑选顺序整体偏移：本该紧接着跑的几个输入没跑，另一些输入又被重复跑了一遍，产出的覆盖结果与记录对不上；恢复过程中还混进了冻结之后才产生的执行结果。问题落在模块 `gsb/batch57-go-safety-vuln-20` 的文件 `fuzz_schedule_snapshot.go`，包名 `task`，核心类型 `FuzzScheduleSnapshot`，负责种子能量、覆盖集合、代次与调度游标的快照和续选。

公开入口（签名与实现文件一致）：

NewFuzzScheduleSnapshot(cfg Config) *FuzzScheduleSnapshot
AddSeed(id string, energy int) error
Seeds() []SeedView
Pick() (string, error)
RecordRun(seedID string) error
Cursor() int
Generation() int
Freeze() error
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Validate(Snapshot) error
Stats() Stats

视图：`SeedView{ID, Energy, Covered}`；`Snapshot` 含种子能量表、覆盖集合、代次、游标与未记录标记；`Stats{Seeds, Covered, Generation, Cursor, Restores}`。视图切片只读。

行为要求：

1. AddSeed 登记种子编号与能量，能量必须为正，重复编号按更新能量处理而不新增条目；空编号被拒绝且不改变集合。
2. Pick 按能量从高到低、能量相同按编号升序挑选，返回选中的编号并把游标推到该条之后；集合为空报 ErrSeedNotFound。
3. 挑选结果在能量不变时完全确定：同一集合反复挑选得到同一顺序，不依赖遍历顺序或随机数。
4. RecordRun 只接受最近一次挑选且尚未记录的编号，记录后把覆盖写入覆盖集合并调整该种子能量；未挑选、已记录或未知编号报 ErrSeedNotFound。
5. 挑选与记录之间允许短暂存在一次未记录的选择，此时生成快照会把未记录标记一起存下，恢复后仍指向同一次挑选。
6. Freeze 冻结调度：冻结期间 Pick、AddSeed、RecordRun 都报 ErrFrozen 且不改变任何状态，冻结期间收到的执行结果不写入覆盖集合，也不推进游标。
7. Snapshot 只在冻结阶段生成，未冻结时报 ErrRestoreBusy；Validate 检查能量全为正、覆盖编号都存在、游标落在零到种子数之间、四者同代次、未记录标记指向的编号存在，任一项不符报 ErrSnapshotCorrupt，快照版本或顶层结构不符报 ErrInvalidSnapshot。
8. Restore 只接受与当前代次一致的快照，代次不一致报 ErrGenerationMismatch；同一时刻只允许一个恢复进行，第二个报 ErrRestoreBusy。
9. 快照游标为负或大于当前种子数报 ErrCursorOutOfRange，恢复被拒绝且当前调度状态保持不变。
10. 恢复后从快照游标继续挑选，不重新排序、不重算能量，下一次 Pick 的结果与快照前紧接着的那次一致。
11. 快照正好落在挑选与记录之间时，恢复后这一次记录仍能对上，不会把同一次执行算成两次，也不会被静默丢弃。
12. 每次成功恢复登记一条审计记录，写明代次、游标与覆盖条目数；快照生成与恢复对调度状态原子生效，恢复期间不混入新的执行结果。

硬约束三类：能量、覆盖、代次与游标必须同代次，恢复后从游标续选且顺序确定；冻结期间不接收执行结果，任何拒绝都不改变现有状态；快照校验整份进行，缺字段或越界整份拒绝，游标恢复写入审计记录。

验收以 FuzzScheduleSnapshot 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
