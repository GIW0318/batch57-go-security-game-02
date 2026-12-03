# batch57-go-safety-sys-20 / mount_exclusive_slot

模块路径：gsb/batch57-go-safety-sys-20
包名：task
实现文件：mount_exclusive_slot.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-sys-20 导入实现）

## 题面

主机加固脚本给同一块设备并发拉起两个挂载上下文，排他开关看着是打开的，结果两个都建成功，还共用同一份可变参数：后一个补的参数把前一个覆盖，已挂好的目录被带偏，安全基线检查当场判不过；更糟的是失败的那次释放时还顺手改动了已挂载目录。问题落在模块 `gsb/batch57-go-safety-sys-20` 的文件 `mount_exclusive_slot.go`，包名 `task`，核心类型 `ExclusiveMountSlot`，负责按源与参数一起裁决挂载上下文的排他占用。

公开入口（签名与实现文件一致）：

NewExclusiveMountSlot() *ExclusiveMountSlot
Open(source, fstype string) (string, error)
SetParam(id, key, value string) error
Create(id string, exclusive bool) error
Attach(id, target string) error
Release(id string) error
Holder(source string) (string, bool)
Digest(id string) (string, error)
Params(id string) ([]Param, error)
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Param{Key, Value}`；`Snapshot` 含上下文表、占用表与版本；`Stats{Contexts, Occupied, Attached, Rejected}`。上下文编号与参数切片只读。

行为要求：

1. Open 分配上下文编号，源与文件系统类型都必须非空，空值报 ErrBadPhase；编号在释放前一直有效，仅打开而不创建不占用排他位。
2. SetParam 只在创建前生效，可写键限定在只读、禁止设备文件、禁止执行等固定集合内，未知键报 ErrUnknownParam；同一键重复写入按后者覆盖。
3. Create 先算参数摘要，再算排他键：排他键由源标识与参数摘要一起组成；排他创建按源独占，非排他创建只允许与同源同摘要的已有占用共用，摘要不同一样拒绝。
4. 同一源同一时刻只允许一个排他占用：排他模式下第二份上下文报 ErrSlotBusy；被拒绝的上下文回到创建前阶段，不改变任何已占用状态。
5. 同一源即使参数不同也必须排他，第二份上下文同样报 ErrSlotBusy，不能因为摘要不同就放行。
6. 不同源即使参数摘要完全相同也互不排他，两个上下文都能创建成功，各自占各自的排他位。
7. 创建成功后参数集固化：再调用 SetParam 报 ErrBadPhase，Params 返回只读切片，摘要不再变化。
8. Attach 只允许创建成功且尚未挂载的上下文，重复挂载报 ErrAlreadyAttached，未知编号报 ErrContextNotFound，未创建阶段挂载报 ErrBadPhase。
9. Release 清空该上下文的排他占用并回到已释放阶段，未创建的上下文释放幂等；失败上下文释放不触碰已挂载目录，目录与参数保持原样。
10. Holder 按源查当前占用者与是否被占，未知源返回空串与 false；Digest 返回参数摘要，未知编号报 ErrContextNotFound。
11. 快照保存每个上下文的源、文件系统类型、参数、摘要、排他键、阶段与挂载目标，以及占用表；恢复时排他键缺失、摘要与参数对不上或版本不符报 ErrInvalidSnapshot，旧状态保持不变，重复恢复幂等。
12. 缺少改挂载许可的上下文创建被拒绝并记一条审计事件；并发 Open、Create、Attach、Release 对同一源原子生效，同一源并发创建只允许一个成功。

硬约束三类：排他键按源与参数共同判定，占用与释放原子生效；失败上下文完全释放、已挂载目录不被污染，成功后的参数固化只读；快照保存排他键与摘要，非法整份拒绝，重复恢复幂等。

验收以 ExclusiveMountSlot 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
