# batch57-go-safety-net-19 / sip_target_refresh_policy

模块路径：gsb/batch57-go-safety-net-19
包名：task
实现文件：sip_target_refresh_policy.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-net-19 导入实现）

## 题面

语音通话的信令防劫持出了怪现象：挂断请求里带了一个新的联系地址，之后的回程请求全被发到这个新地址；另一些对话刷新失败后，旧地址被悄悄覆盖，回程直接丢了；还有早期对话在确认之前就被改写了目标，未确认的分支因此能把回程引到别处。请在本工程的 gsb/batch57-go-safety-net-19 模块中修复对话远端目标的刷新策略，文件名 sip_target_refresh_policy.go，类型 SipTargetRefreshPolicy，核心对象是远端目标刷新与路由集。

对话从早期走到已确认；目标从旧走到待刷新，再落到新目标或者保持旧目标；请求分可刷新与普通两类。刷新被采纳、被拒绝、对话被终止，都要在会话审计里留下按顺序可查的记录，任何一条失效路径都不能静默处理。

路由集与目标是两笔账：目标可以因为可刷新的请求而更换，路由集只在对话确认时确定一次，之后无论刷新成功与否都不变动。刷新后的请求要按新目标与原有路由集一起算下一跳，两笔账混在一起，回程就会发到旧地址或者绕过既定的中转路径。

对外公开的接口至少包含以下这些，签名需保持自洽：
- func NewSipTargetRefreshPolicy() *SipTargetRefreshPolicy
- func (p *SipTargetRefreshPolicy) Confirm(dialogID, target string) error
- func (p *SipTargetRefreshPolicy) Refresh(dialogID, method, contact string, cseq int64) error
- func (p *SipTargetRefreshPolicy) Target(dialogID string) (string, error)
- func (p *SipTargetRefreshPolicy) CanRefresh(method string) bool
- func (p *SipTargetRefreshPolicy) NextHop(dialogID string) (string, error)
- func (p *SipTargetRefreshPolicy) RouteSet(dialogID string) ([]string, error)
- func (p *SipTargetRefreshPolicy) History(dialogID string) ([]RefreshRecord, error)
- func (p *SipTargetRefreshPolicy) Terminate(dialogID string) error
- func (p *SipTargetRefreshPolicy) Snapshot() ([]byte, error)
- func (p *SipTargetRefreshPolicy) Restore(data []byte) error
- func (p *SipTargetRefreshPolicy) Stats() TargetRefreshStats

行为与边界要求：
1. 只有 INVITE 与 UPDATE 属于可刷新方法，CanRefresh 对它们返回真，对其余方法一律返回假。
2. 挂断请求 BYE 即使携带合法联系地址也不得刷新目标，Refresh 返回 ErrNotTargetRefresh，旧目标保持原值，路由集不变。这一侧是本次故障的直接来源，判定必须落在方法上而不是落在有没有带联系地址上。
3. 早期对话不接受刷新，返回 ErrEarlyDialog；只有确认之后的对话才允许更换目标。
4. 联系地址为空或只有空白字符时返回 ErrEmptyContact，旧目标保留，审计里记一条拒绝。
5. 刷新要求 CSeq 严格大于该对话已记录的值；方法不在白名单、对话处于早期、CSeq 未推进，三者都按拒绝处理，一律不动旧目标。
6. 刷新成功后目标整体换成新联系地址，路由集保持原样，NextHop 按新目标与原有路由集一起计算。这是另一个易漏边界，别把刷新顺手写成路由集更新。
7. 刷新失败时旧目标必须完整保留：换目标要么整体替换，要么原封不动，不能先写一半再校验。
8. 对话终止后任何刷新与查询返回 ErrDialogTerminated；未登记的对话返回 ErrDialogNotFound。
9. 审计记录按发生顺序追加，包含刷新、拒绝与终止三类；查询审计是只读操作，不改变当前目标与路由集。
10. 路由集查询返回副本，外部修改不影响内部状态；路由集只在确认时设定一次，刷新路径不得改写。
11. 并发下同一对话的刷新要么整体生效要么整体不生效，读目标与读路由集都看不到中间值。
12. 快照保存对话状态、当前目标、路由集与审计记录；恢复后早期对话仍然拒绝刷新，快照损坏或截断返回 ErrInvalidSnapshot。

硬约束：可刷新方法按白名单判定，不按请求是否携带联系地址判定；刷新失败必须保留旧目标；刷新永不改动路由集；目标与路由集在同一时刻对外可见，快照恢复后原样生效。

验收以 SipTargetRefreshPolicy 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
