# batch57-go-game-render-21 / command_chunk_planner

模块路径：gsb/batch57-go-game-render-21
包名：task
实现文件：command_chunk_planner.go
用例目录：tests/（package task，经 gsb/batch57-go-game-render-21 导入实现）

## 题面

阴影通道上线后，部分机型每一帧都会闪一下：命令序列超过单块上限被切开时，切点正好落在渲染通道中间，前半段画了一半就被提交，后半段另起一块；屏障对也被拆到两块里，查询区间跨块之后结果对不上；调试标记单独落在块尾，重放时配不成对。日志里还能看到块序号跳号，一条超限命令被丢掉也没有任何提示。请在本工程的 gsb/batch57-go-game-render-21 模块中修复命令分块，文件名 command_chunk_planner.go，类型 CommandChunkPlanner，核心对象是命令分块计划与安全边界。

命令从待编码走到已编码，再决定可切还是不可切；块从打开到关闭再到提交；渲染通道从开始到结束。分块只能落在安全边界上，切点前后拼起来必须与整段执行完全一致，画面不能因为多切了一刀就变样。

公开的类型与入口如下，签名需与实现文件一致：
- type Chunk struct { Index int; Bytes int; Commands int; FirstCommand int }
- type Command struct { Kind string; Bytes int; Flags uint32; Pass string }
- type ChunkStats struct { Planned int; Rejected int; MaxChunkBytes int; MaxChunkCommands int }
- func NewCommandChunkPlanner(maxBytes, maxCommands int) *CommandChunkPlanner
- func (p *CommandChunkPlanner) Append(kind string, bytes int, flags uint32) error
- func (p *CommandChunkPlanner) BeginPass(name string) error
- func (p *CommandChunkPlanner) EndPass() error
- func (p *CommandChunkPlanner) Barrier() error
- func (p *CommandChunkPlanner) BeginQuery(id string) error
- func (p *CommandChunkPlanner) EndQuery(id string) error
- func (p *CommandChunkPlanner) Plan() ([]Chunk, error)
- func (p *CommandChunkPlanner) Chunks() []Chunk
- func (p *CommandChunkPlanner) Bytes(chunk int) (int, error)
- func (p *CommandChunkPlanner) Snapshot() ([]byte, error)
- func (p *CommandChunkPlanner) Restore(data []byte) error
- func (p *CommandChunkPlanner) Stats() ChunkStats

行为与边界要求：
1. 两个上限都必须是正数，任一非法时所有编码与计划操作返回 ErrInvalidLimit，不得按零值上限静默切块。
2. 单条命令的字节数必须为正，为零或负数返回 ErrEmptyCommand，该条不进入序列。
3. 单条命令的字节数超过每块上限时立即返回 ErrCommandTooLarge，整条拒绝，不进入序列也不做截断。
4. 渲染通道必须成对且不能嵌套，结束一个没有开始的通道、或在一个通道里再开一个，返回 ErrPassUnbalanced。
5. 屏障按对提交：连续两个屏障算一对，落单的屏障在计划时返回 ErrBarrierSplit，屏障对不允许被切到两块里。
6. 查询开始与结束必须带同一个标识并按顺序配对，标识不符、重复开始或重复结束返回 ErrQueryUnbalanced。
7. 查询区间必须完整落在同一块里：哪怕区间内只有很少几条命令、剩余空间还够，也不能在区间内部切块，只能等区间结束后再切。
8. 调试标记允许跨块，但必须成对；单独一个标记不能作为切点，也不能成为一块的边界。
9. 计划只在安全边界切块：渲染通道之外、屏障对之后、查询区间之外、调试标记对之外；每块的字节数与条数都不得超过上限。
10. 块序号从零开始连续递增，不跳号不重复；把各块按序号拼回去，命令顺序与原始序列逐条一致。
11. 计划与统计都是读操作，不改变待分块序列；Bytes 对越界块号返回错误；Stats 给出每块的字节数与条数，多次调用结果一致。
12. 快照保存待分块序列与已提交的块划分；恢复时校验结构，损坏或块序号不连续返回 ErrInvalidSnapshot，现场不变。

硬约束：只在安全边界切块，块序号连续，拆分前后执行语义一致；单条超限直接拒绝，不允许静默丢弃或截断；计划与查询只读，同一序列反复计划得到相同划分；快照恢复前后待分块序列与块划分连续。

验收以 CommandChunkPlanner 的 go test ./... 15 条用例全过为准；不得修改或跳过用例，不得按固定输入写死；并发与恢复自行验证，全部使用标准库在本地实现。

## 运行方式

```bash
go build ./...
go vet ./...
gofmt -l .
go test ./... -count=1
```
