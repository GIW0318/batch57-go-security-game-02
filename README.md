# batch57-go-safety-sys-18 / mount_move_swap

模块路径：gsb/batch57-go-safety-sys-18
包名：task
实现文件：mount_move_swap.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-sys-18 导入实现）

## 题面

主机加固服务在夜间巡检时发现移动挂载的结果和预期不一致：一个挂载从旧位置移到新位置时，如果目标位置本来就挂着别的内容，新旧两层会叠在一起，同一路径下能同时看到两套目录；旧挂载上的禁止设备标志还跟着带到了新挂载，新位置因此也不能创建设备节点；有一次移动中途失败，源位置和目标位置都被改坏，只能整机重启才恢复。待改的包是 gsb/batch57-go-safety-sys-18，文件名 mount_move_swap.go，主类型 MountMoveSwap，职责是登记挂载句柄与目标位点，校验移动关系，并在替换、卸载与恢复之间保持位点表一致。

对外接口至少包含以下这些，签名需保持自洽：
- func NewMountMoveSwap() *MountMoveSwap
- func (m *MountMoveSwap) AddMount(id, ns, path string, flags uint64) error
- func (m *MountMoveSwap) Move(id, target string) (SwapReport, error)
- func (m *MountMoveSwap) Slot(target string) (MountView, bool)
- func (m *MountMoveSwap) Detach(id string) error
- func (m *MountMoveSwap) Flags(id string) (uint64, bool)
- func (m *MountMoveSwap) CheckTarget(id, target string) error
- func (m *MountMoveSwap) Digest(id string) string
- func (m *MountMoveSwap) Snapshot() ([]byte, error)
- func (m *MountMoveSwap) Restore(data []byte) error
- func (m *MountMoveSwap) Stats() MountStats

行为与边界要求：
1. 挂载句柄按标识唯一登记，同一标识重复登记返回 ErrSlotBusy，未登记标识的移动、卸载与查询返回 ErrMountNotFound。
2. 移动前校验源与目标在同一挂载命名空间，不一致返回 ErrNamespaceMismatch，源与目标的位置和标志都不改动。
3. 目标位点是源路径的后代时拒绝，返回 ErrTargetDescendant，源与目标都保持原样，位点表与句柄表完全不变。
4. 目标位点已有其他挂载时按显式替换处理：旧挂载整体卸载，位点只留新挂载，不允许两层叠加，也不允许旧内容从新路径透出。
5. 替换成功后旧挂载的句柄不再指向新挂载，用旧标识查询标志、摘要或再次卸载都返回 ErrMountNotFound，新挂载只由移动后的句柄代表。
6. 移动成功后源位置不再可见，源位点回到空闲，同一挂载在任一时刻最多出现在一个位点上。
7. 新挂载的标志完整取自登记时给出的值，不继承被替换挂载的任何位，尤其是禁止设备标志；标志查询只返回该句柄自身的值。
8. 任何一步失败时移动整体不生效，源与目标的位置、标志与句柄都保持移动前状态，返回 ErrMoveFailed，不留半完成的位点。
9. 移动与替换必须原子完成，位点表在任何时刻读到的都是移动前或移动后的完整状态；并发移动同一挂载只有一笔成功，另一笔返回 ErrMoveFailed 且不改变位点。
10. 预检入口只做判断不做改动，预检通过也不代表随后一定成功；预检不消耗句柄，不改变位点，也不改变标志。
11. 摘要由挂载标识、命名空间、路径与标志共同决定，移动后路径变化摘要随之变化；摘要相同的两个句柄不能指向不同内容。
12. 快照保存位点表、每个句柄的命名空间、路径、标志以及移动前后的对应关系；恢复后位点查询与标志查询和导出前一致，坏快照返回 ErrInvalidSnapshot 且现有位点表与标志保持原样。

不可让步：移动与替换对源位点、目标位点与句柄表的改动必须全有或全无，任何时刻读到的位点表都不能是半截状态；目标已有挂载只能整体替换，不能叠层，替换后旧句柄必须失效；新挂载的标志只来自自身登记值；快照必须完整带回位点表与标志，恢复后的可见关系与中断前一致。

验收以 MountMoveSwap 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
