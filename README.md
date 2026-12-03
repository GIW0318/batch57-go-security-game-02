# batch57-go-game-other-19 / tutorial_hint_suppression

模块路径：gsb/batch57-go-game-other-19
包名：task
实现文件：tutorial_hint_suppression.go
用例目录：tests/（package task，经 gsb/batch57-go-game-other-19 导入实现）

## 题面
新手引导上线后收到一批玩家反馈：过场动画正播着，屏幕底下照样弹出“按 E 拾取”的提示，动画一结束又同时蹦出三四条，遮住了刚露出来的血量条；更麻烦的是，被弹过的那几条在设置里显示已经看过，玩家重进关卡再也不会出现，只能对着空白提示区域发呆。追下去发现，提示系统根本没有区分场景上下文，过场、战斗、菜单和加载期间照常求值放行，积压的提示在解除的瞬间一起涌了出来。同一段引导在两个关卡里表现还不一样，加载快的机器上几乎看不到提示，加载慢的机器上提示连成一片。问题落在模块 `gsb/batch57-go-game-other-19` 的文件 `tutorial_hint_suppression.go`，包名 `task`，核心类型 `TutorialHintSuppression`，负责教学提示的抑制上下文、放行节流与放行前重新求值。

公开入口（签名与实现文件一致）：

NewTutorialHintSuppression(maxHints int) (*TutorialHintSuppression, error)
Enter(reason string) error
Leave(reason string) error
Suppressed() bool
Offer(id, state string) error
Release(tick int64) (string, error)
Pending() []string
Snapshot() (Snapshot, error) 与 Restore(Snapshot) error
Stats() Stats

视图：`Snapshot{Contexts, Hints, Shown, Released, Tick}`；`Stats{Depth, Registered, Released, Dropped, Shown}`。

行为要求：

1. 构造校验：提示上限小于等于零报 ErrHintLimit；在册提示数达到上限后再 Offer 报 ErrHintLimit，且不登记该提示。
2. Enter 接受过场、战斗、菜单、加载四种原因，未知原因报 ErrReasonUnknown；同一原因重复 Enter 按嵌套层数累加，不覆盖已有层，层数用于判断是否全部解除。
3. Suppressed 在任意一层上下文激活期间为 true，只有全部 Leave 之后才为 false；Leave 没有对应 Enter 时报 ErrContextUnbalanced。
4. 抑制期间 Offer 只登记提示，不消耗一次性标记，也不启动冷却。
5. 抑制期间不得把提示标记为已展示：解除上下文后已展示计数仍为零，冷却表保持为空，一次性标记保持未使用状态。
6. Release 在未抑制时每个逻辑 tick 最多放行一条；多条同时满足时按登记顺序取第一条，其余保留到下一个 tick，tick 不前进时不会放行第二条。
7. 上下文解除当刻即使有多条满足，也只能放行一条，不得一次清空积压。
8. 放行前重新求值：状态已不满足的提示直接丢弃，不展示、不写冷却，也不进入已展示集合。
9. 未知提示在 Release、查询与 Pending 中报 ErrHintUnknown；已丢弃的提示不再出现在 Pending 里。
10. Pending 按登记顺序返回等待放行的提示编号；抑制期间保持原样，不被清空也不被重排。
11. 上下文可以嵌套：先进入战斗再进入菜单，只解除战斗时仍处于抑制，必须两层都解除才恢复放行。
12. 快照保存上下文层栈、提示登记表、展示与冷却状态以及当前 tick，恢复后 Suppressed、Pending 与 Stats 一致，非法快照报 ErrInvalidSnapshot，重复恢复幂等。

硬约束三类：抑制期间不求值、不标记、不启冷却；解除后每个逻辑 tick 最多放行一条，放行顺序确定；上下文嵌套按层栈整体生效，快照恢复后层栈、登记表与冷却状态一致。

验收以 TutorialHintSuppression 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。
## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
