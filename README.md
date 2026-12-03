# batch57-go-safety-auth-20 / oidc_endpoint_origin_pin

模块路径：gsb/batch57-go-safety-auth-20
包名：task
实现文件：oidc_endpoint_origin_pin.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-auth-20 导入实现）

## 题面

接入方按提供方文档接完了授权流程，联调却一直卡在兑换环节：应答里的签发方字符串和登记的一模一样，令牌端点却指向另一家的地址，接入方只比对了签发方就放行，凭据被签给了错误的实体；安全团队复核时还发现，端点返回 302 跳转时代码依然跟着走，跳转后的地址完全没校验，元数据过了时限也照样能兑换。问题落在模块 `gsb/batch57-go-safety-auth-20` 的文件 `oidc_endpoint_origin_pin.go`，包名 `task`，核心类型 `OidcEndpointOriginPin`，负责把签发方、令牌端点来源与密钥来源绑定在同一家提供方上，并在兑换前逐项校验。

公开入口（签名与实现文件一致）：

NewOidcEndpointOriginPin(skewTicks int64) (*OidcEndpointOriginPin, error)
Register(providerID, issuer, tokenOrigin, jwksOrigin string, expiresTick int64) error
Begin(providerID, state, redirectURI string, tick int64) error
Callback(providerID, issuer, tokenOrigin, code string, tick int64) error
Exchange(providerID, code string, tick int64) (Grant, error)
RefreshMetadata(providerID string, expiresTick, tick int64) error
Expire(tick int64) int
GetMetadata(providerID string) (ProviderMetadata, bool)
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`ProviderMetadata{Issuer, TokenOrigin, JwksOrigin, ExpiresTick}`；`Grant{Provider, Code, IssuedTick}`；`Snapshot{Providers, States, Expired}`；`Stats{Active, Expired, Denied, States}`。

行为要求：

1. Register 校验必填项：签发方为空报 ErrIssuerMismatch，令牌端点来源或密钥来源为空报 ErrOriginMismatch；同一编号重复登记按元数据刷新处理，到期 tick 不得早于当前值。
2. 来源按协议、主机与端口三段精确比较，缺省端口按协议补齐，主机名大小写归一，路径不参与比较；任一段不同即报 ErrOriginMismatch，比较前不做前缀或通配匹配。
3. Begin 为提供方签发一次性 state 并记录跳转地址，未知提供方报 ErrProviderUnknown；同一 state 重复 Begin 视为冲突，旧 state 立即作废，之后按 ErrStateUnknown 处理。
4. Callback 校验 state、签发方与令牌端点来源：state 未知报 ErrStateUnknown，签发方与登记不一致报 ErrIssuerMismatch，不一致时 state 不被消耗。
5. 签发方字符串相同但令牌端点端口不同，必须按来源不同拒绝，报 ErrOriginMismatch，不能因为签发方相等就放行。
6. 令牌端点返回跳转时不得跟随，报 ErrRedirectRefused，兑换就地终止且 state 不被消耗。
7. 签发方、令牌端点来源与密钥来源三者同属一家才允许 Exchange 换取凭据；任一来源分属另一家报 ErrExchangeDenied，不得给出部分凭据。
8. 元数据到期后一律失败关闭：Expire 把到期 tick 小于等于当前 tick 的提供方标记为过期，此后兑换报 ErrMetadataExpired。
9. 元数据在到期当刻到达，按已过期处理，报 ErrMetadataExpired，当刻不给任何宽限。
10. 同一 state 只能兑换一次，重复兑换报 ErrExchangeDenied，不产生第二份凭据；兑换对同一提供方原子生效。
11. Expire 与 Exchange 并发时过期判定优先，已过期提供方的兑换不得成功；快照保存元数据、来源绑定、state 表与到期时刻，恢复后逐项一致，非法快照报 ErrInvalidSnapshot，重复恢复幂等。
12. GetMetadata 返回副本，调用方改写不影响内部绑定；RefreshMetadata 只能把到期 tick 往后推，不允许回退；Stats 给出生效、过期、拒绝计数与在册 state 数。

硬约束三类：三源必须同属一家，来源精确比较且拒绝跳转；元数据过期失败关闭，到期当刻即视为过期；兑换对同一提供方原子生效，快照保存来源绑定与到期时刻。

验收以 OidcEndpointOriginPin 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
