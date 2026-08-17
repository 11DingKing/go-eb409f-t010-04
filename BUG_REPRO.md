# Bug Reproduction

## 包的性质

当前 test_model_fix 保存的是被测模型修复后的结果源码，不是初始含 Bug 源码。要复现原始缺陷，必须检出下面固定的 parent SHA；不要在当前修复结果源码上期待重新出现修复前失败。生成系统使用的可信验证补丁和完整验证日志仅在本地留存，不提交到结果分支。

## 问题现象

帮我排查巡检超时升级漏掉一半的问题，先不要修改代码。

现场（为了快速复现把班次时长设成 3 秒、后台检查间隔 1 秒）：同一个机舱派了两个巡检任务，A 被巡检员点了开始但一直没填单，B 从头到尾没人动。班次结束、后台检查跑过之后：

- B 正常升级：GET /api/inspections 里 "status":3（escalated），escalated_at 有值，escalated_to=duty_chief；
- A 一直停在 "status":1（in_progress），escalated_at 为空，值班长永远收不到这条的升级提醒；
- GET /api/notifications 里 inspection_escalated 只有 1 条。

按规程“班前必须填单、超时自动升级值班长”，A 这种已经开工却没填单的恰恰是最该升级的。

请定位是哪个 Go 文件、哪个符号的什么行为造成这个现象，说明它如何一步步让已开工未填单的任务永远进不了升级流程、以及为什么没开工的任务不受影响，并给出实际的代码阅读或定向复现证据。这一轮只要诊断结论，请先不要改动仓库里的代码。

## 含 Bug 版本

- 仓库：11DingKing/go-eb409f-t010-04
- 仓库地址：https://github.com/11DingKing/go-eb409f-t010-04.git
- parent SHA：5af95742661af78c9cc900d25ce6f8a5c2ae8111

## 复现步骤

```bash
git clone -- https://github.com/11DingKing/go-eb409f-t010-04.git bug-repro
cd bug-repro
git checkout --detach 5af95742661af78c9cc900d25ce6f8a5c2ae8111
go test ./... -run "^TestOverdueInspectionEscalatesAfterShiftEnd$" -count=1 -v
```

## 双架构完整错误信息

### linux/amd64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestOverdueInspectionEscalatesAfterShiftEnd$" -count=1 -v
?   	github.com/ejina/esd/cmd/server	[no test files]
=== RUN   TestOverdueInspectionEscalatesAfterShiftEnd
    inspection_overdue_test.go:43: escalated inspections = 1, want 2
    inspection_overdue_test.go:51: started-but-unfilled task status = in_progress, want escalated
    inspection_overdue_test.go:54: started-but-unfilled task escalated_to = "", want duty_chief
    inspection_overdue_test.go:57: started-but-unfilled task escalated_at must be recorded
--- FAIL: TestOverdueInspectionEscalatesAfterShiftEnd (0.00s)
FAIL
FAIL	github.com/ejina/esd/internal/app	0.040s
?   	github.com/ejina/esd/internal/config	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/domain	0.037s [no tests to run]
?   	github.com/ejina/esd/internal/httpapi	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/notify	0.033s [no tests to run]
?   	github.com/ejina/esd/internal/store	[no test files]
FAIL

```

stderr：

```text
(empty)
```

### linux/arm64

- 容器内复现预期退出码：1
- 容器内复现实际退出码：1

stdout：

```text
$ go test ./... -run "^TestOverdueInspectionEscalatesAfterShiftEnd$" -count=1 -v
?   	github.com/ejina/esd/cmd/server	[no test files]
=== RUN   TestOverdueInspectionEscalatesAfterShiftEnd
    inspection_overdue_test.go:43: escalated inspections = 1, want 2
    inspection_overdue_test.go:51: started-but-unfilled task status = in_progress, want escalated
    inspection_overdue_test.go:54: started-but-unfilled task escalated_to = "", want duty_chief
    inspection_overdue_test.go:57: started-but-unfilled task escalated_at must be recorded
--- FAIL: TestOverdueInspectionEscalatesAfterShiftEnd (0.00s)
FAIL
FAIL	github.com/ejina/esd/internal/app	0.002s
?   	github.com/ejina/esd/internal/config	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/domain	0.002s [no tests to run]
?   	github.com/ejina/esd/internal/httpapi	[no test files]
testing: warning: no tests to run
PASS
ok  	github.com/ejina/esd/internal/notify	0.002s [no tests to run]
?   	github.com/ejina/esd/internal/store	[no test files]
FAIL

```

stderr：

```text
(empty)
```

## 通过条件

准确定位 internal/domain/inspection.go 的 (*InspectionTask).IsOverdue
说明它把 InspectionInProgress 与 InspectionCompleted / InspectionEscalated 一起当作无需再判超时的状态提前 return false 之后，(*EscalationWorker).checkInspections 的过滤如何短路、升级计数、Escalate 写入（EscalatedAt / EscalatedTo）与 inspection_escalated 通知全部不发生的完整因果链，并解释 InspectionAssigned 为何仍能升级
结论有代码阅读或定向复现证据（如 go test ./... -run '^TestOverdueInspectionEscalatesAfterShiftEnd$' -count=1 -v）；目标仓库保持零改动
