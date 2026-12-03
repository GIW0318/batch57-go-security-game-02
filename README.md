# batch57-go-safety-vuln-18 / crash_seed_retention

模块路径：gsb/batch57-go-safety-vuln-18
包名：task
实现文件：crash_seed_retention.go
用例目录：tests/（package task，经 gsb/batch57-go-safety-vuln-18 导入实现）

## 题面

崩溃分析服务最近出现了重复上报：白天刚被标记保留的崩溃种子，夜里被普通清理删掉，复现链断掉，第二天同一个缺陷又被当成新发现上报一次；同一崩溃指纹的种子在列表里各占一条，簇统计一直是散的；被淘汰的种子连最小的复现命令摘要都没留下，只能人工回忆。待改的包是 gsb/batch57-go-safety-vuln-18，文件名 crash_seed_retention.go，主类型 CrashSeedRetention，职责是登记崩溃种子、维护保留状态与簇归属，并让清理、淘汰与恢复都留下可核对的记录。

对外接口至少包含以下这些，签名需保持自洽：
- func NewCrashSeedRetention() *CrashSeedRetention
- func (c *CrashSeedRetention) AddSeed(id, parent, crashHash string) error
- func (c *CrashSeedRetention) Retain(id string) error
- func (c *CrashSeedRetention) Promote(id string) error
- func (c *CrashSeedRetention) Discard(id string) error
- func (c *CrashSeedRetention) Cluster(crashHash string) ([]SeedView, error)
- func (c *CrashSeedRetention) Cleanup(ids []string) (CleanupReport, error)
- func (c *CrashSeedRetention) Repro(id string) (ReproInfo, error)
- func (c *CrashSeedRetention) Validate() error
- func (c *CrashSeedRetention) Seeds() []SeedView
- func (c *CrashSeedRetention) Buckets() []ClusterView
- func (c *CrashSeedRetention) Snapshot() ([]byte, error)
- func (c *CrashSeedRetention) Restore(data []byte) error
- func (c *CrashSeedRetention) Stats() RetentionStats

行为与边界要求：
1. 种子按标识唯一登记，记录父种子与崩溃指纹；同一标识重复登记且指纹相同视为幂等，指纹不同返回 ErrClusterConflict，两条都不入簇。
2. 普通状态的种子不享受保留保护，清理时可以删除；删除后其所在簇的成员数同步减少，父关系保留供追溯。
3. 进入保留区的种子只能由显式提升或淘汰改变状态，普通清理扫描到它必须跳过，并在报告里记为跳过，不得删除。
4. 对已删除标识请求保留返回 ErrSeedNotFound，不生成幽灵记录，也不影响其他种子。
5. 淘汰后种子离开保留区，但崩溃指纹与最小复现摘要必须留下，复现查询仍能取到命令摘要；从未记录过复现信息的标识返回 ErrReproMissing。
6. 淘汰后再次被清理时按普通状态处理，不允许重复计入保留统计，也不允许把已留存的复现信息第二次擦除。
7. 同一崩溃指纹的种子归入同一簇并按登记顺序给出；指纹相同但调用栈不同时必须分别记录调用栈摘要，簇内不合并成一条，统计同时给出指纹簇与差异数。
8. 未进入保留区的种子提升返回 ErrNotRetained，状态与统计保持不变。
9. 已提升的种子再次提升或再次保留返回 ErrAlreadyPromoted，不产生重复记录；已淘汰的种子不能再提升，返回 ErrNotRetained。
10. 清理逐个处理传入标识并返回每条结果与跳过原因；同一次清理调用内重复的标识只处理一次，顺序无关但内容确定。
11. 校验入口检查父种子存在、簇归属与指纹一致、保留状态与提升淘汰记录一致，不一致返回具体错误码，不修改任何记录。
12. 快照保存种子状态、父关系、指纹、簇归属、复现摘要与提升淘汰记录；恢复后簇查询与复现查询和导出前一致，坏快照返回 ErrInvalidSnapshot 且现场不变。

不可让步：保留区不能被普通清理删除，保留与淘汰都必须留下可核对的记录；同一指纹必须归入同一簇，调用栈差异不得被抹平；淘汰后复现摘要必须留存，不得随状态变化丢失；清理与状态变更对统计和簇表的改动必须全有或全无，快照必须完整带回状态与归属，恢复后与中断前一致。

验收以 CrashSeedRetention 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
