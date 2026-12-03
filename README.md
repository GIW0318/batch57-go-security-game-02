# batch57-go-safety-auth-22 / saml_holder_key_thumbprint

模块路径：gsb/batch57-go-safety-auth-22
包名：task
实现文件：saml_holder_key_thumbprint.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-auth-22 导入实现）

## 题面

单点登录接入方出现了越权会话：一条持有者确认断言的密钥指纹与声明值明明对不上，服务端仍然建立了会话；断言没有携带任何密钥材料时，被当成普通承载式凭据直接放行；一个断言带了两个材料，第二个才与指纹匹配，服务端只检查第一个就拒绝了；同一枚持有证明编号还能重复使用多次。安全团队复现后发现，指纹大小写与分隔符差异也被误判成不匹配。问题落在模块 `gsb/batch57-go-safety-auth-22` 的文件 `saml_holder_key_thumbprint.go`，核心类型 `SamlHolderKeyThumbprint`，负责持有者密钥材料与指纹匹配。

公开入口（签名与实现文件一致）：

NewSamlHolderKeyThumbprint(maxProofs int) *SamlHolderKeyThumbprint
RegisterTrustedThumbprint(spID, thumbprint string) error
RevokeThumbprint(spID, thumbprint string) error
Validate(spID, assertionID string, materials []HolderKeyMaterial, declaredThumbprint, proofID string, tick int64) error
ConsumeProof(proofID string) error
Expire(tick int64) int
GetMaterial(assertionID string) (HolderKeyMaterial, error)
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`HolderKeyMaterial{ID, Chain, Thumbprint}`；`AssertionResult{AssertionID, ProofID, Accepted, Tick}`；`Stats{Trusted, Revoked, Accepted, Rejected, Reused}`。身份提供方标识、断言编号与证明编号都用字符串。

行为要求：

1. 受信指纹按身份提供方分组登记；指纹必须是非空的十六进制串，长度与字符不合法返回 ErrThumbprintMalformed。
2. 指纹比较前先做规范化：去掉冒号、空格与连字符并统一小写；规范化后精确相等才算匹配，顺序与长度都不得放宽。
3. 声明指纹带冒号且全部大写时，规范化后与登记的十六进制串相等按匹配处理，不得因为表面写法不同而拒绝。
4. 材料列表为空返回 ErrMaterialMissing，失败关闭，不建立会话，也不记录断言结果。
5. 断言可以携带多个材料，只要有任意一个材料的指纹与声明值匹配即接受；不能只取第一个材料判断，第二个才匹配时同样接受。
6. 所有材料都不匹配返回 ErrThumbprintMismatch；某个材料指纹格式非法返回 ErrThumbprintMalformed，均不建立会话。
7. 匹配到的指纹必须属于该身份提供方的受信集合，不属于则返回 ErrChainUntrusted；已吊销指纹返回 ErrThumbprintRevoked，吊销立即生效。
8. 证明编号只能使用一次，重复使用返回 ErrProofReused，已接受断言的结果不受影响。
9. 同一断言重复提交按幂等处理：内容一致返回首次结果，内容不同返回 ErrAssertionRejected，不改变已记录结果。
10. 已用证明编号占用名额，名额上限由构造参数给出；名额用尽时新的校验失败关闭，返回 ErrAssertionRejected，Expire 按逻辑 tick 释放超期编号后恢复可用。
11. GetMaterial 返回断言绑定的材料，未知断言编号返回 ErrMaterialMissing；Expire 返回本次释放的编号数量，过期判定只按逻辑 tick。
12. 快照保存受信指纹、吊销指纹、已用证明编号、断言结果与材料记录；恢复后逐项一致，非法快照返回 ErrInvalidSnapshot，重复恢复幂等；校验与恢复对同一状态原子生效。

硬约束三类：指纹规范化后精确比较，缺失或多材料无匹配一律失败关闭；证明编号只用一次，吊销立即生效；快照保存指纹与证明编号，重复恢复幂等。

验收以 SamlHolderKeyThumbprint 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
