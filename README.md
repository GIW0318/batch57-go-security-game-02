# batch57-go-game-other-21 / progress_high_water

模块路径：gsb/batch57-go-game-other-21
包名：task
实现文件：progress_high_water.go
用例目录：tests/（package task，经 gsb/batch57-go-game-other-21 导入实现）

## 题面

跨端存档合并出了事故：掌机端把统一进度报到了八十分，随后主机端连上来只报到五十分，统一进度却被压回五十，玩家以为存档倒退；两个设备端各打一半进度时，统一里程碑也没有取两者的较大值；还有一次，设备端上报了没有登记映射的编号，系统把它当成新里程碑直接计入。玩家反复登录后进度来回跳。问题落在模块 `gsb/batch57-go-game-other-21` 的文件 `progress_high_water.go`，核心类型 `ProgressHighWater`，负责跨端里程碑映射与统一进度高水位合并。

公开入口（签名与实现文件一致）：

NewProgressHighWater(devices []string, maxMappings int) *ProgressHighWater
Map(device, deviceMilestone, canonical string) error
Unmap(device, deviceMilestone string) error
Report(device, deviceMilestone string, value int, seq int64) error
Canonical(name string) (Progress, error)
DeviceView(device string) (DeviceProgress, error)
Unlocked(canonical string) (bool, error)
Revision() int64
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Progress{Value, Reached, UpdatedBy}`；`DeviceProgress{Values map[string]int, LastSeq int64}`；`Stats{Devices, Mappings, Accepted, Ignored, Rejected}`。设备端在构造时登记，里程碑编号是字符串。

行为要求：

1. 设备端必须在构造时给出；未登记设备端的上报返回 ErrDeviceUnknown，统一进度与其他设备视图不变。
2. 映射把设备端自己的里程碑编号换成统一里程碑；同一设备端编号只能对应一个统一里程碑，改成另一个值返回 ErrMappingConflict，重复登记同一映射按幂等处理。
3. 不同设备端的编号可以映射到同一个统一里程碑；同一统一里程碑由多个设备端共同推进。
4. 未登记映射的上报整条拒绝，返回 ErrMilestoneUnknown，不写入设备视图，也不改变统一进度与修订号。
5. 进度值取零到一百的整数；负值或超过一百返回 ErrInvalidValue，状态不变。
6. 上报按设备端与序号幂等：同一设备端同一序号重放返回成功，计数与进度都不再变化；序号小于该设备端已接受的最大序号返回 ErrStaleSequence，且不写入。
7. 统一进度只能单调不减：取所有设备端已接受上报的最大值，任何较晚到达的低值都不降低它。
8. 两个设备端映射到同一统一里程碑时，统一进度取两者上报的较大值，各自设备视图保留自己的数值，互不覆盖。
9. 同一设备端后续上报更低的值，即使序号更大，也不得降低统一进度；该低值只记录在该设备自己视图里。
10. 停用映射后，该编号的上报按未登记处理并返回 ErrMilestoneUnknown；已经计入的统一进度不回退。
11. Unlocked 表示统一里程碑是否到达满值；Revision 只在接受上报时递增，被忽略、被拒绝或重放的上报都不改变修订号；Stats 给出接受、忽略与拒绝的计数。
12. 快照保存设备端、映射、设备视图、统一进度与修订号；恢复后逐项一致，非法快照返回 ErrInvalidSnapshot，重复恢复幂等；上报与恢复对同一状态原子生效。

硬约束三类：统一进度单调不减且只取最大值；上报按设备端与序号幂等，旧序号不得覆盖新状态；未登记映射整条拒绝不写入，快照恢复后修订号连续。

验收以 ProgressHighWater 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
