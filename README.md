# batch57-go-safety-sys-19 / mount_fd_reference

模块路径：gsb/batch57-go-safety-sys-19
包名：task
实现文件：mount_fd_reference.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-sys-19 导入实现）

## 题面

主机加固脚本把已打开的描述符作为挂载参数交给挂载上下文，调用方随后关闭自己的副本，挂载却照样建成了，而且指向另一个刚被复用的编号；另一次是两个上下文共享同一个描述符，其中一个释放之后，另一个创建直接失败。请在本工程的 gsb/batch57-go-safety-sys-19 模块中修复挂载描述符的引用接管，文件名 mount_fd_reference.go，类型 MountFdReference，核心对象是挂载上下文与描述符引用。

引用从借用走到已接管，再到已释放；上下文从参数中走到已创建，再到已挂载；描述符从打开走到已关闭，关闭后不可再被接管。参数写入、创建、挂载、释放四个阶段前后关系明确，越阶段操作一律拒绝并交代原因。

账要算清：同一描述符被几个上下文引用就记几份，谁的创建都不该被别人的释放拖垮；计数只能减到零，不能为负；重复关闭同一引用不能造成第二次释放。

对外公开的接口至少包含以下这些，签名需保持自洽：
- func NewMountFdReference() *MountFdReference
- func (m *MountFdReference) NewContext(id string) error
- func (m *MountFdReference) RegisterFd(path, kind string) (int, error)
- func (m *MountFdReference) Open(contextID, source, fstype string) error
- func (m *MountFdReference) SetFd(contextID, key string, fd int) error
- func (m *MountFdReference) SetString(contextID, key, value string) error
- func (m *MountFdReference) Create(contextID string) error
- func (m *MountFdReference) Attach(contextID, target string) error
- func (m *MountFdReference) ReleaseFd(contextID, key string) error
- func (m *MountFdReference) CallerClose(fd int) error
- func (m *MountFdReference) RefCount(fd int) int
- func (m *MountFdReference) Params(contextID string) []Param
- func (m *MountFdReference) Snapshot() Snapshot
- func (m *MountFdReference) Restore(Snapshot) error
- func (m *MountFdReference) Stats() Stats

行为与边界要求：
1. 写入描述符参数的那一刻，上下文就接管一份独立引用，计数加一；调用方随后关闭自己的副本不影响之后的创建，创建结果仍指向原文件。这一侧是故障核心，接管必须发生在写入时而非创建时。
2. 已关闭的描述符作为参数写入返回 ErrFdClosed，不进入参数集，计数也不增加。
3. 描述符类型不符，比如参数键要求普通文件而登记的是目录或套接字，返回 ErrFdTypeMismatch，参数集保持原样。
4. 两个上下文引用同一描述符时各自记一份，计数为二；关闭其中一个之后，另一个的创建照常成功。这是另一个易漏边界，共享引用不能连坐。
5. 创建成功后上下文释放自己那份引用，计数减一；创建失败引用保持，修正参数后可再次创建。
6. 重复释放幂等：同一参数键第二次释放返回成功但计数不再变化；计数已经归零后还有人关闭同一描述符，返回 ErrDoubleRelease 且计数保持零。
7. 参数只能在打开之后、创建之前写入，越阶段写入返回 ErrBadPhase；创建之后再改参数同样返回 ErrBadPhase。
8. 上下文不存在返回 ErrContextNotFound；对尚未创建的上下文调用 Attach 返回 ErrBadPhase。
9. Attach 失败不释放已创建的目标，也不改动引用计数；挂载成功后上下文进入已挂载，再写参数返回 ErrBadPhase。
10. 调用方关闭自己的副本与上下文释放引用互不干扰，先关哪一边都不影响另一边的计数。
11. 快照保存每个上下文的阶段、参数键与各描述符的引用计数；恢复后创建与释放的结果与未中断时一致。
12. 恢复时引用计数为负或参数键重复返回 ErrInvalidSnapshot，现有状态保持不动；并发下接管与释放要么整体生效要么整体不生效，计数读不到中间值。

硬约束：写入参数即接管独立引用，接管与计数在同一时刻完成；只有创建成功才释放上下文引用；重复释放幂等且计数不为负；共享同一描述符的多个上下文互不影响；引用计数随快照保存并在恢复后原样生效。

验收以 MountFdReference 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
