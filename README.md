# batch57-go-game-av-20 / resample_group_snapshot

模块路径：gsb/batch57-go-game-av-20
包名：task
实现文件：resample_group_snapshot.go
用例目录：tests/（package task，经 gsb/batch57-go-game-av-20 导入实现）

## 题面

多路重采样组支持暂停与继续：现场把组停住，存一份进度；重启后按存档恢复，各路相位余量却没了，组输出样本序号往回跳了一截，同一段声音被重复播了两遍，接缝处还多了一声咔哒；同一份进度被恢复两次，内部的校正计数还一直往上涨。问题落在模块 `gsb/batch57-go-game-av-20` 的文件 `resample_group_snapshot.go`，包名 `task`，核心类型 `ResampleGroupSnapshot`，负责相位组在暂停点的快照、校验与恢复。

公开入口（签名与实现文件一致）：

NewResampleGroupSnapshot(cfg Config) *ResampleGroupSnapshot
Join(streamID string) error
Advance(frames int) error
Pause() error
Resume() error
Capture() (GroupSnapshot, error)
Validate(s GroupSnapshot) error
Restore(s GroupSnapshot) error
Origin() int
Residue(streamID string) (int, bool)
Emitted(streamID string) int
Corrections() int
Stats() Stats

视图：`Config{Ratio, InitialResidue}`；`GroupSnapshot` 含组原点、比率、代次、每路余量、已输出数与入组偏移；`Stats{Channels, Origin, Paused, Restores, Corrections}`。快照按值传递，改动副本不影响组内状态。

行为要求：

1. 构造时给定比率与初始余量，组原点从零开始；Join 加入一路并记下入组偏移，空编号或重复加入报 ErrLaneMissing。
2. Advance 只在推进阶段接受正帧数，按比率给每路累加余量，满一个比率折算成一次输出；非正帧数被拒绝且不改变任何余量。
3. Pause 把组停在当前原点并冻结各路余量，重复 Pause 幂等；暂停期间 Advance 被拒绝，Resume 只在暂停阶段生效，重复 Resume 幂等。
4. Capture 只在暂停阶段可用，推进中调用报 ErrRestoreConflict；快照包含组原点、比率、代次、每路余量、已输出数与入组偏移，缺字段报 ErrSnapshotInvalid。
5. Validate 校验快照内部一致：比率非零、已输出数非负、入组偏移与路集合一致，任何一项不符报 ErrSnapshotInvalid；每路余量超出零到比率的范围报 ErrResidueMismatch。
6. Restore 只在暂停阶段进行，推进中恢复报 ErrRestoreConflict；当前组原点与快照原点不一致时报 ErrOriginRegression，绝不悄悄回退或补跳。
7. 快照里的路在当前组里不存在、当前组某一路不在快照里，都报 ErrLaneMissing，不按零补齐；快照已输出数小于当前已输出数报 ErrEmittedRegression。
8. 恢复成功后各路已输出数与余量都回到快照点，继续推进时首个输出紧接快照时刻，不重复不跳跃；恢复本身不让组转入推进阶段。
9. 快照余量与当前可推导余量不一致时，按快照校正该路余量并登记一次校正，Corrections 返回累计次数；余量一致时校正次数不变。
10. 同一快照恢复两次幂等：状态与校正次数都不再变化；暂停阶段恢复另一份不同快照报 ErrRestoreConflict。
11. 暂停后组又推进了一段再恢复，原点已经不一致，必须整体拒绝并使当前状态保持不变，不能把组拉回旧原点。
12. 快照代次在每次生成后递增，代次不符的快照恢复报 ErrSnapshotInvalid；并发推进、暂停与恢复对组原子生效，任何一次拒绝都不留下半改的余量。

硬约束三类：恢复只在暂停点进行且原点必须一致；恢复后输出序号紧接快照时刻，余量按快照校正并登记；重复恢复幂等，并发推进与恢复原子，拒绝时状态保持不变。

验收以 ResampleGroupSnapshot 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
