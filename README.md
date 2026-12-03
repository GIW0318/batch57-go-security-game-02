# batch57-go-safety-net-20 / sip_dialog_tombstone

模块路径：gsb/batch57-go-safety-net-20
包名：task
实现文件：sip_dialog_tombstone.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-net-20 导入实现）

## 题面

网络侧的告警是这样描述的：一次通话已经被挂断，几秒后迟到的 BYE 又被受理，两端状态直接错位；同一时间新呼叫却建不起来，注册表显示对话数已满，而实际还在通话的只有一半，另一半全是挂断后没清掉的残留记录；把注册表整表重启后这些残留又全回来了，占位一点没减少。抓包看下来，迟到请求和正常请求走的是同一条受理路径，没有任何终止标记可查。问题落在模块 `gsb/batch57-go-safety-net-20` 的文件 `sip_dialog_tombstone.go`，包名 `task`，核心类型 `SipDialogTombstone`，负责对话终止墓碑、活跃配额与到期清理。

公开入口（签名与实现文件一致）：

NewSipDialogTombstone(maxDialogs, tombstoneTicks int64) (*SipDialogTombstone, error)
Terminate(dialogID string, tick int64) error
Admit(dialogID, method string) error
IsTombstone(dialogID string) bool
Expire(tick int64) int
Usage() (active, limit int)
ActiveCount() int
TombstoneCount() int
List() []string
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Snapshot{Active, Tombstones, Expires, Limit}`；`Stats{Active, Tombstones, Expired, Rejected}`。

行为要求：

1. 构造校验：对话数上限小于等于零报 ErrDialogLimit，墓碑保留窗口小于等于零报 ErrTombstoneExpired，失败时不产生可用实例。
2. Admit 接纳对话内请求：新对话登记为活跃并返回成功；同一对话重复请求按幂等处理，不重复占用配额，方法名只用于审计，不改变接纳判定。
3. 活跃对话数达到上限时，新对话请求报 ErrDialogLimit，且不淘汰任何活跃对话。
4. Terminate 把对话转为墓碑，此后同一对话的任何请求报 ErrDialogTerminated，未知对话报 ErrDialogNotFound，墓碑保留终止时刻用于计算到期。
5. 墓碑单独计数，不占活跃配额：活跃已满而墓碑再多，新对话仍能建立成功，活跃计数与上限保持不变。
6. 活跃满员时终止一个对话会释放配额，新对话随即可建立，但墓碑数量不影响接纳判定。
7. 墓碑按逻辑 tick 保留固定窗口：保留期内 IsTombstone 为 true，到期由 Expire 清理，清理后 IsTombstone 变为 false，窗口按逻辑 tick 严格计算，不依赖真实时钟。
8. 墓碑到期清理后，同一标识的请求按不存在拒绝，报 ErrDialogNotFound，不得恢复成活跃对话，也不得被重新登记。
9. 同一 Call-ID 的多个分支共享配额但各自独立：一个分支终止只影响该分支，其他分支继续活跃，分支共用同一个 Call-ID 但计数各自独立。
10. Usage 同时返回活跃数与上限，第一个返回值等于 ActiveCount；ActiveCount 与 TombstoneCount 分别统计，二者不得互相包含。
11. 快照保存活跃集合、墓碑集合、各自到期 tick 与配额使用，恢复后计数与判定一致，非法快照报 ErrInvalidSnapshot，重复恢复幂等。
12. Terminate、Admit 与 Expire 对同一对话原子生效；到期判定精确到 tick，到期当刻即视为过期；清理与拒绝各写一条会话审计记录，重启恢复后未到期的墓碑继续按原到期时刻计算。

硬约束三类：终止后一律拒绝对话内请求；墓碑不占活跃配额，满员不淘汰活跃对话；墓碑按 tick 精确到期清理，快照恢复后计数与到期时刻一致。

验收以 SipDialogTombstone 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。
## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
