# TODO

## push/pull 混合式执行（不离开界面）

目前 push/pull 通过 `tea.ExecProcess` 挂起 TUI、把终端交还给 git（为了支持交互式认证），完成后恢复界面。

改进方向——混合式：

1. 先在后台静默执行 git（捕获输出，不挂起 TUI），状态栏显示 spinner
2. 执行成功 → 直接在界面内显示结果，全程不离开 TUI
3. 执行失败且疑似需要认证（如 exit code 非零、输出含 authentication / permission denied / could not read Username 等）→ 再挂起 TUI 交还终端重试，让凭据提示正常交互
4. 前提：静默执行时凭据需已缓存（credential helper / ssh-agent），否则首次就会落到挂起路径

涉及文件：`internal/ui/update.go`（startExec / execDoneMsg）、`internal/actions/actions.go`（Push/Pull 需支持捕获输出模式）。
