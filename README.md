# batch57-go-safety-auth-19 / oidc_callback_registry

模块路径：gsb/batch57-go-safety-auth-19
包名：task
实现文件：oidc_callback_registry.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-auth-19 导入实现）

## 题面

统一登录入口最近出了两起串号：一家提供方发起的授权，应答却落到另一家登记的回调地址上，状态串被错的那家消费掉，用户再点一次就提示状态失效；追查发现回调只按接入方的全局集合校验，没有区分是哪家提供方登记的。另有两处放宽：末尾多一个斜杠、端口不同都被当成同一个回调；已经停用的回调仍然接收迟到的应答，还把状态串一起消耗了。待改的包是 gsb/batch57-go-safety-auth-19，文件名 oidc_callback_registry.go，主类型 OidcCallbackRegistry，职责是按提供方登记回调、在发起时锁定所用回调、在应答时做精确比对，并保证状态串不被错家消耗。

对外接口至少包含以下这些，签名需保持自洽：
- func NewOidcCallbackRegistry(maxCallbacks int) *OidcCallbackRegistry
- func (o *OidcCallbackRegistry) Register(providerID, uri string) error
- func (o *OidcCallbackRegistry) Disable(providerID, uri string) error
- func (o *OidcCallbackRegistry) Begin(providerID, uri, state string, tick int) error
- func (o *OidcCallbackRegistry) Callback(providerID, uri, state string, tick int) (CallbackResult, error)
- func (o *OidcCallbackRegistry) Expire(tick int) int
- func (o *OidcCallbackRegistry) Registrations(providerID string) []RegistrationView
- func (o *OidcCallbackRegistry) CheckRegistered(providerID, uri string) (bool, error)
- func (o *OidcCallbackRegistry) Snapshot() ([]byte, error)
- func (o *OidcCallbackRegistry) Restore(data []byte) error
- func (o *OidcCallbackRegistry) Stats() CallbackStats

行为与边界要求：
1. 回调按提供方分别登记，比较协议、主机、端口与路径四段，末尾斜杠、大小写主机与默认端口写法都不得放宽，不一致返回 ErrCallbackMismatch。
2. 未登记回调返回 ErrCallbackUnknown；发起时使用未登记回调既不创建状态串也不消耗状态串。
3. 发起时锁定提供方与所用回调并生成状态串，同一状态串只能应答一次，重复应答返回 ErrStateUnknown。
4. 应答必须与该提供方登记的同一回调完全一致；甲家发起的应答送到乙家登记的回调返回 ErrCallbackMismatch，状态串不被消耗，甲家之后仍可正常应答。
5. 两家提供方登记同一路径但主机不同时，按各自提供方的局部登记判定，不按路径合并，也不回退到全局集合。
6. 停用回调后，用该回调发起返回 ErrCallbackDisabled；停用前已经发出的应答在到达时同样返回 ErrCallbackDisabled，且状态串保持未消耗，不改变任何登记。
7. 停用只是标记，不删除登记；重新登记同一回调后可以恢复使用，恢复后此前未应答的状态串仍按原状态处理。
8. 登记条数受上限约束，超过上限返回 ErrLimitExceeded，已有登记不变；上限只约束登记条数，不约束状态串数量。
9. 状态串按逻辑刻过期，超过期限的应答返回 ErrStateExpired，过期清理只处理到期项并返回条数。
10. 登记冲突以提供方局部登记为准，不允许用全局登记覆盖局部；同一提供方重复登记同一回调幂等，不产生第二条。
11. 快照保存各提供方的登记项、停用标记与未应答的状态串；恢复后登记查询、停用状态与应答判定和导出前一致，坏快照返回 ErrInvalidSnapshot 且现场不变。
12. 应答校验与状态串消耗必须原子完成，并发应答同一状态串只有一笔成功，另一笔返回 ErrStateUnknown，不出现两边都成功或状态串被半消耗。

不可让步：回调一律按提供方局部登记精确匹配，四段任一不同即拒绝，不得按路径放宽或回退全局；未登记、停用与不匹配的回调都不得消耗状态串；状态串一次性使用，校验与消耗必须原子完成；快照必须完整带回登记、停用标记与状态串，恢复后的判定与中断前一致。

验收以 OidcCallbackRegistry 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
