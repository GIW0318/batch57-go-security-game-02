# batch57-go-game-other-18 / tutorial_hint_cooldown

模块路径：gsb/batch57-go-game-other-18
包名：task
实现文件：tutorial_hint_cooldown.go
用例目录：tests/（package task，经 gsb/batch57-go-game-other-18 导入实现）

## 题面

新手引导的提示刚被关掉，下一帧又弹了出来，差一刻都不到；玩家在设置里选过不再提示，点了一次清除冷却之后它又回来了；同一个提示换个角色、换个场景仍然被压着不出现；统计里还有一处对不上：提示关闭时把一次性展示标记一起清掉，导致同一提示被重复计数。待改的包是 gsb/batch57-go-game-other-18，文件名 tutorial_hint_cooldown.go，主类型 TutorialHintCooldown，职责是按逻辑刻维护提示的关闭、冷却与永久抑制，并保证不同上下文之间互不影响。

对外接口至少包含以下这些，签名需保持自洽：
- func NewTutorialHintCooldown(defaultCooldown int) *TutorialHintCooldown
- func (t *TutorialHintCooldown) SetCooldown(id string, ticks int) error
- func (t *TutorialHintCooldown) Dismiss(id, context string, tick int) error
- func (t *TutorialHintCooldown) Suppress(id string) error
- func (t *TutorialHintCooldown) ClearCooldown(id, context string) error
- func (t *TutorialHintCooldown) Eligible(id, context string, tick int) (bool, error)
- func (t *TutorialHintCooldown) CooldownOf(id, context string) (CooldownWindow, bool)
- func (t *TutorialHintCooldown) Remaining(id, context string, tick int) int
- func (t *TutorialHintCooldown) Snapshot() ([]byte, error)
- func (t *TutorialHintCooldown) Restore(data []byte) error
- func (t *TutorialHintCooldown) Stats() HintStats

行为与边界要求：
1. 提示按标识登记，未登记提示的任何操作返回 ErrHintUnknown；冷却长度为负或为零返回 ErrCooldownInvalid，默认长度只用于未单独设置长度的提示。
2. 冷却按提示与上下文键分别记录，一个上下文的关闭不影响另一个上下文；上下文键为空或未登记返回 ErrContextUnknown。
3. 关闭时记录关闭刻与生效的冷却长度，关闭不改变一次性展示标记，标记按原值保存，不因关闭被清零。
4. 当前刻达到关闭刻加冷却长度时提示重新可触发，恰好等于边界也算可触发；差一刻仍不可触发。
5. 冷却只按逻辑刻推进，不读取系统时间；同一刻重复查询结果一致，逻辑刻回退视为非法输入，不改变任何记录。
6. 永久抑制与冷却分开记录，抑制后判定恒为不可触发；清除冷却只清冷却窗口，不解除永久抑制，抑制状态继续生效。
7. 对已抑制提示设置冷却或再次关闭返回 ErrHintSuppressed，抑制状态与冷却窗口都不变。
8. 清除冷却只作用于指定提示与上下文，其他上下文与其他提示的冷却不受影响；清除不存在的冷却窗口不报错也不创建记录。
9. 冷却长度逐条设置，未单独设置时取默认值；设置只影响之后发生的关闭，已经开始的冷却按关闭时记录的长度走完。
10. 同一提示同一上下文重复关闭以最后一次关闭刻重新计时，冷却窗口不叠加也不延长。
11. 快照保存每条提示的抑制状态、一次性标记、每个上下文的关闭刻与冷却长度；恢复后可触发判定与冷却查询同导出前一致，坏快照返回 ErrInvalidSnapshot 且现场不变。
12. 统计给出各提示的可触发次数、冷却中的上下文数与抑制数；同一输入序列重复执行结果完全一致，不依赖内部遍历顺序。

不可让步：冷却一律按逻辑刻计算，不读系统时间，边界取大于等于，关闭刻加冷却长度当刻即可触发；永久抑制独立于冷却，清冷却不得解除；冷却按提示与上下文隔离，换角色换场景不得共享；快照必须完整带回抑制、标记与关闭刻，恢复后的判定与中断前一致。

验收以 TutorialHintCooldown 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
