# batch57-go-game-av-18 / resample_group_split

模块路径：gsb/batch57-go-game-av-18
包名：task
实现文件：resample_group_split.go
用例目录：tests/（package task，经 gsb/batch57-go-game-av-18 导入实现）

## 题面

直播音频网关在设备切换采样率后出现了周期性回声：切换的那一路还留在原来的相位组里，按旧比率继续推进，把整组的原点拖偏，输出整体偏移；拆组过程中同一路成员被两个组同时写入，输出里出现重复帧；旧组留下的句柄还能写进新组，新组又把旧组的原点继承走了。待改的包是 gsb/batch57-go-game-av-18，文件名 resample_group_split.go，主类型 ResampleGroupSplit，职责是登记采样流、按比率建立并锁定组、在比率变化时拆组重建，并保证每一帧每个成员只归属一个组。

对外接口至少包含以下这些，签名需保持自洽：
- func NewResampleGroupSplit(cfg Config) *ResampleGroupSplit
- func (r *ResampleGroupSplit) Lock(inRate, outRate int) (int, error)
- func (r *ResampleGroupSplit) Split(streamID string, newInRate int) (int, error)
- func (r *ResampleGroupSplit) Join(groupID int, streamID string) error
- func (r *ResampleGroupSplit) Leave(groupID int, streamID string) error
- func (r *ResampleGroupSplit) GroupOf(streamID string) (int, bool)
- func (r *ResampleGroupSplit) Origin(groupID int) int
- func (r *ResampleGroupSplit) Advance(groupID, frames int) error
- func (r *ResampleGroupSplit) SetMaxGroups(n int) error
- func (r *ResampleGroupSplit) Snapshot() ([]byte, error)
- func (r *ResampleGroupSplit) Restore(data []byte) error
- func (r *ResampleGroupSplit) Stats() GroupStats

行为与边界要求：
1. 组按编号唯一建立，锁定后输入输出比率固定；同一比率的组可以复用已锁定的组，但拆组产生的新组即使比率与原组相同也分配新编号与新代际，不复用旧组编号。
2. 每路采样流在同一时刻只属于一个组，未登记或未加入的流查询归属返回不存在；对未登记流的拆组返回 ErrStreamNotFound。
3. 比率没有变化时拆组返回 ErrRateUnchanged，成员归属与组状态都保持原样；比率变化必须离组后重建，不允许原地修改比率。
4. 同一成员重复拆组返回 ErrAlreadySplit，不产生第二个新组，原组成员表与原点不变。
5. 拆组时旧组继续服务其余成员并保持原点不动，新组有独立原点，不继承旧组原点，两组的推进互不影响。
6. 拆组与建组在同一帧边界内原子完成，任一帧内同一成员只属于一个组，不会出现同时属于两组或两个组都不认的中间状态。
7. 旧代际的组句柄不能向新代际的组写入，越代写入返回 ErrCrossGroupWrite；已关闭组的任何推进返回 ErrGroupClosed。
8. 拆组后旧组只剩一个成员时仍保持锁定，不自动解散，编号、比率与原点都不变。
9. 组数量受上限约束，达到上限再建组返回 ErrGroupLimit，原组与成员不变；上限调整只影响之后新建，不追溯关闭已有组。
10. 加入已关闭组返回 ErrGroupClosed；离开不属于该成员的组返回 ErrStreamNotFound，且不改变两个组的成员表。
11. 推进按帧累加，同一组同一帧重复推进结果一致，已推进帧数与原点不因重复调用改变；输出顺序必须确定，不依赖内部遍历顺序。
12. 快照保存组编号、代际、锁定比率、原点、成员归属与已推进帧数；恢复后归属查询、原点与帧数和导出前一致，坏快照返回 ErrInvalidSnapshot 且现场不变。

不可让步：拆组与建组必须原子完成，同一成员在同一帧只能属于一个组，旧代际句柄不得写入新组；旧组原点保持、新组原点独立，禁止继承或原地改比率；组数受上限约束，超限只能拒绝不能挤掉已有组；快照必须完整带回代际、原点与归属，恢复后的组结构必须与中断前一致。

验收以 ResampleGroupSplit 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
