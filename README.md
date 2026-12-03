# batch57-go-safety-net-21 / sts_scope_guard

模块路径：gsb/batch57-go-safety-net-21
包名：task
实现文件：sts_scope_guard.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-net-21 导入实现）

## 题面

网关的强制加密上线一周，仍有子域走明文：父域策略明确写了包含子域，子域请求却按未命中放行；子域后来自己补了一条策略，更深一层的孙域既不吃子域策略，也不再回到祖父策略，直接裸奔；把子域策略清掉之后，父域覆盖也没有恢复。排查发现回溯父域时把最近的策略丢在了半路，还有一处判定往存储里写了计数。请在本工程的 gsb/batch57-go-safety-net-21 模块中修复主机策略的范围判定，文件名 sts_scope_guard.go，类型 StsScopeGuard，核心对象是策略与父域覆盖范围。

主机的策略状态有三种落点：精确策略、从父域继承、被覆盖；子域一旦自建策略，就从无到已建立，并截断更深层的继承；一次查询只有提升与放行两种结论。继承关系的解释必须唯一，不能出现同一台主机在不同调用方眼里范围不同的情况。

公开的类型与入口如下，签名需与实现文件一致：
- type Policy struct { Host string; MaxAge int64; IncludeSubDomains bool; Preload bool; Generation int64; Origin string }
- type Verdict struct { Upgrade bool; Policy Policy }
- type Generation int64
- type ScopeStats struct { Hosts, Covered, Inherited, Expired int }
- func NewStsScopeGuard(maxHosts int) *StsScopeGuard
- func (g *StsScopeGuard) Observe(host string, maxAge int64, includeSubDomains, preload bool, tick int64) (Generation, error)
- func (g *StsScopeGuard) Check(host, scheme string, tick int64) (Verdict, error)
- func (g *StsScopeGuard) Resolve(host string, tick int64) (Policy, error)
- func (g *StsScopeGuard) InScope(host string, tick int64) (bool, error)
- func (g *StsScopeGuard) Clear(host string, tick int64) error
- func (g *StsScopeGuard) Sweep(tick int64) int
- func (g *StsScopeGuard) Snapshot() ([]byte, error)
- func (g *StsScopeGuard) Restore(data []byte) error
- func (g *StsScopeGuard) Stats() ScopeStats

行为与边界要求：
1. 主机名必须是不带协议、端口与路径的小写域名，非法输入返回 ErrHostInvalid；三条入口都先做这一层校验。
2. 有效期取观察时给出的秒数，负数返回 ErrMaxAgeInvalid；有效期为零却要求包含子域、或声明预载却要求包含子域的组合返回 ErrHeaderInvalid，不予登记。
3. 观察按主机存放一条策略，重复观察同一台主机整体替换旧策略并递增代次；代次单调，不因为清除而回退。
4. 查询从精确主机出发向父域回溯，取最近一条存在的策略作为生效策略；一条策略都没有时返回 ErrPolicyNotFound。
5. 生效策略带包含子域时覆盖所有未自建策略的后代；精确主机自身优先于继承，不被父域策略改写结论。
6. 后代一旦自建策略，继承链就在这一层截断：即使该策略不带包含子域，更深层也不再回落到祖父策略。
7. 清除子域策略后父域覆盖立即恢复，孙域重新按祖父策略判定，不需要重建任何记录。
8. 判定只看生效策略与请求协议：要求加密而请求是明文时报提升，已是加密时报放行，没有生效策略时按放行处理；预载标记随策略返回，不改变判定。
9. 判定与解析都是纯读：不写策略、不改代次、不动计数；同一输入连续查询两次结果完全一致，统计数字也不变。
10. 主机条目数不得超过构造参数给定的上限，超过返回 ErrHostLimit；Sweep 按逻辑时刻清出失效策略并腾出位置。
11. 快照深拷贝策略、代次与覆盖关系；恢复时若快照代次落后于当前代次返回 ErrStaleGeneration，损坏或结构不符返回 ErrInvalidSnapshot，两种情况都不改变现场。
12. 观察、清除与清理对同一主机原子生效；并发判定不得看到半写入的策略，也不得在清理中读到已被清空的中间状态。

硬约束：查询与解析只读，不写策略、不改代次、不动计数，同一输入多次查询结论一致；父域覆盖与子域截断只有一种解释，子域清除后父域覆盖立即恢复；观察、清除与清理对同一主机原子生效，没有半写入状态；快照深拷贝策略、代次与覆盖关系，恢复失败时现场不变。

验收以 StsScopeGuard 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
