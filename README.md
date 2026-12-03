# batch57-go-safety-auth-21 / saml_confirmation_method_policy

模块路径：gsb/batch57-go-safety-auth-21
包名：task
实现文件：saml_confirmation_method_policy.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-auth-21 导入实现）

## 题面

身份接入方收到一批可疑登录：断言里写明该操作要求持有者密钥，接收侧却按 bearer 一路放行，拾到断言的人没有出示任何密钥材料就建立了会话；把方法标识写成大小写不同的同名值，也被当成允许的方法；策略已经停用，旧断言仍在放行；同一条断言被重复提交，系统照样接受。请在本工程的 gsb/batch57-go-safety-auth-21 模块中修复主体确认方法的校验，文件名 saml_confirmation_method_policy.go，类型 SamlConfirmationMethodPolicy，核心对象是主体确认方法与断言接收策略。

断言从已接收出发，按确认方法是否命中走到已接受或已拒绝；策略按服务提供方与操作登记，登记之后生效，也可以被停用；每一份确认自身还有待校验、通过、失败三种结果。方法命中与数据有效必须同时成立，缺一项就按失败关闭处理，宁可拒绝也不能放行。

公开的类型与入口如下，签名需与实现文件一致：
- type ConfirmationMethod struct { Method, Recipient string; NotOnOrAfter int64 }
- type AssertionAcceptancePolicy struct { SPID, Operation string; Methods []string; Disabled bool }
- type PolicyStats struct { Accepted, Rejected, Expired int }
- func NewSamlConfirmationMethodPolicy(maxAssertions int) *SamlConfirmationMethodPolicy
- func (p *SamlConfirmationMethodPolicy) SetPolicy(spID, operation string, methods []string) error
- func (p *SamlConfirmationMethodPolicy) DisablePolicy(spID, operation string) error
- func (p *SamlConfirmationMethodPolicy) GetPolicy(spID, operation string) (AssertionAcceptancePolicy, error)
- func (p *SamlConfirmationMethodPolicy) Validate(spID, operation, assertionID string, confirmations []ConfirmationMethod, recipient string, tick int64) error
- func (p *SamlConfirmationMethodPolicy) ConsumeAssertion(assertionID string) error
- func (p *SamlConfirmationMethodPolicy) Expire(tick int64) int
- func (p *SamlConfirmationMethodPolicy) Snapshot() ([]byte, error)
- func (p *SamlConfirmationMethodPolicy) Restore(data []byte) error
- func (p *SamlConfirmationMethodPolicy) Stats() PolicyStats

行为与边界要求：
1. 策略按服务提供方与操作登记，未登记的组合返回 ErrPolicyUnknown；登记时方法集合为空也按未登记处理，不允许解释成允许全部。
2. 重复登记同一组合按幂等处理：新集合整体替换旧集合并返回成功，已接受的断言记录保持不变。
3. 停用立即生效且可重复执行：停用组合上的校验返回 ErrPolicyDisabled，再次停用不改变任何状态，停用后仍能读回原集合与停用标记。
4. 调用方没有给出任何确认时返回 ErrMethodMissing，不能因为表面上没有方法要检查就放行。
5. 确认方法不在该组合的集合内返回 ErrMethodNotAllowed；bearer 类确认用于要求持有者密钥的操作，同样返回 ErrMethodNotAllowed。
6. 不认识的确认方法一律失败关闭，按不在集合内处理，不得降级成 bearer 或任意方法。
7. 方法标识按精确文本比对：大小写不同、末尾多一个斜杠、前后带空白都视为不同方法，按不匹配拒绝，不做任何归一化。
8. 断言级接收方与登记目标不符返回 ErrRecipientMismatch；断言在失效时刻到达，按闭区间判定，等于即失效，返回 ErrAssertionExpired。
9. 一条断言可以携带多个确认：前一个确认不成立不影响后一个确认成立，只要存在一个方法命中且自身数据有效的确认，整条断言按通过处理，只有全部确认都不成立才拒绝。
10. 已接受断言的编号被记录，同一编号再次校验返回 ErrAssertionReused；Expire 按逻辑时刻清出失效记录后，编号才可以重新进入。
11. 已接受断言的记录数不得超过构造参数给定的上限，达到上限后新断言按失败关闭拒绝，不得挤掉仍然有效的记录。
12. 快照保存策略、停用标记与已接受断言编号；恢复时交叉校验，快照损坏或与现场矛盾返回 ErrInvalidSnapshot，失败时现场不变。

硬约束：停用与校验必须原子，停用返回之后不允许再有断言经该组合通过；多确认判定与记录写入是一步，不能出现判定通过却没记下的中间态；重复登记、重复停用、重复校验一律幂等，旧状态不得覆盖新状态；快照恢复前后策略、停用标记与已接受编号连续。

验收以 SamlConfirmationMethodPolicy 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
