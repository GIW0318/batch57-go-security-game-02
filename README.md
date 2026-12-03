# batch57-go-game-render-19 / depth_stencil_format_negotiator

模块路径：gsb/batch57-go-game-render-19
包名：task
实现文件：depth_stencil_format_negotiator.go
用例目录：tests/（package task，经 gsb/batch57-go-game-render-19 导入实现）

## 题面

新机型上需要模板测试的关卡，角色描边整片消失，深度目标看起来建出来了，模板分量却是空的；另一些机型把深度与模板拆成两张图，只绑定了深度那一面，模板读取越界后整帧花屏。请在本工程的 gsb/batch57-go-game-render-19 模块中修复深度模板目标的选择，文件名 depth_stencil_format_negotiator.go，类型 DepthStencilFormatNegotiator，核心对象是深度模板格式与分量打包。

请求先带深度位宽，再带是否需要模板、采样数与用途；格式分打包、分离与缺失三种，打包格式在同一个目标里同时含深度与模板分量，分离格式要分别绑定深度面与模板面；视图分深度面、模板面与合并三种。协商每一步都要按请求逐项校验，不能拿差不多的格式顶上。

选择结果必须可预期：同样的登记与同样的请求，重复协商得到同一个格式；登记顺序变化不改变结果。渲染帧里最怕协商结果抖动，前一帧有模板、后一帧没有，描边就会闪。

对外公开的接口至少包含以下这些，签名需保持自洽：
- func NewDepthStencilFormatNegotiator() *DepthStencilFormatNegotiator
- func (n *DepthStencilFormatNegotiator) RegisterFormat(name string, depthBits, stencilBits, maxSamples int, usages ...string) error
- func (n *DepthStencilFormatNegotiator) Negotiate(req FormatRequest) (FormatChoice, error)
- func (n *DepthStencilFormatNegotiator) Candidates(req FormatRequest) []string
- func (n *DepthStencilFormatNegotiator) Select(req FormatRequest) (FormatChoice, error)
- func (n *DepthStencilFormatNegotiator) SupportsAspect(format, aspect string) bool
- func (n *DepthStencilFormatNegotiator) AspectView(format, aspect string) (AspectBinding, error)
- func (n *DepthStencilFormatNegotiator) Explain(format string) string
- func (n *DepthStencilFormatNegotiator) Stats() NegotiatorStats
- func (n *DepthStencilFormatNegotiator) Snapshot() ([]byte, error)
- func (n *DepthStencilFormatNegotiator) Restore(data []byte) error

行为与边界要求：
1. 登记格式要求名称非空、深度位宽为正，否则返回 ErrUnknownFormat；同名登记就地更新，之后的协商按新能力计算。
2. 用途要分开判定：只读深度采样与模板测试是两件事，纯深度格式能满足前者，不能满足后者。这一条是本次故障的根子，两个用途不能合并成一个布尔。
3. 需要模板测试时只能选含模板分量的格式；登记表里只有纯深度格式时返回 ErrStencilMissing，不得降级凑合。
4. 深度位宽不得低于请求值：请求二十四位而候选只有十六位时返回 ErrDepthBitsInsufficient，不拿低位深顶包。
5. 采样数不得超过格式上限，超出的候选直接从名单里排除；排除后没有候选时返回 ErrSampleCountUnsupported。
6. 打包格式与分离格式同时可用时优先打包格式；只有不存在打包候选时才允许走分离方案。
7. 分离方案要求深度面与模板面属于同一附件组且采样数一致；只绑定深度面时返回 ErrAspectUnsupported，两个面都绑好才算完成。这是另一个易漏边界，检查要落在整组绑定上而非单个面。
8. SupportsAspect 对合并视图只在打包格式上为真；分离格式的合并视图为假，查询分离格式的合并视图返回 ErrAspectUnsupported。
9. 请求无法满足时返回 ErrNoCandidate，并把缺失项写清楚：缺模板分量、深度位宽不足、采样数超限，三者可以同时出现。
10. 选择必须确定：同一请求在同一登记集合下重复协商得到同一格式，并列时按格式名字典序取第一个。
11. 对未登记格式做能力查询或解释返回 ErrUnknownFormat；Candidates 只列满足全部硬性条件的格式。
12. 快照保存登记表与最近一次协商结果；恢复后重新协商得到同样的选择，损坏快照返回 ErrInvalidSnapshot；登记与协商并发时读不到半更新状态。

硬约束：需要模板时必须选含模板分量的格式；深度位宽不低于请求值、采样数不超过上限；分离方案必须两个面同时绑定；协商结果确定且可重复；登记表与选择结果随快照保存并在恢复后原样生效。

验收以 DepthStencilFormatNegotiator 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
