# git-glance

多仓库 git 状态一览的终端工具：一次扫描目录树中的所有 git 仓库，在一个列表里看到每个仓库的分支、未提交改动、ahead/behind 和最后提交时间，并直接对它们执行 push / pull / 打开文件管理器。

用 Go + [Bubble Tea](https://github.com/charmbracelet/bubbletea) 编写，调用系统 `git` 命令（而不是 go-git 库），因此 SSH 密钥、凭据助手、代理配置的行为和你在终端里完全一致。

## 构建

```sh
go build -o git-glance ./cmd/git-glance
```

## 使用

```sh
git-glance            # 扫描当前目录
git-glance ~/Code     # 扫描指定目录
```

## 按键

| 按键 | 功能 |
| --- | --- |
| `j` / `k`（`↑`/`↓`） | 上下移动光标 |
| `g` / `G` | 跳到首 / 尾 |
| `t` | 切换 tree / list 视图（tree 视图按目录分组，目录行可折叠，显示子树聚合状态） |
| `space` | list 视图：多选仓库；tree 视图：多选仓库 / 折叠目录 |
| `enter` | 进入仓库详情（文件列表、分支、同步状态），`esc` 返回；tree 视图中对目录行折叠/展开 |
| `p` | pull（`--ff-only`，不会产生意外的 merge 提交），作用于所有已选仓库，未选则为光标所在仓库 |
| `P` | push，作用范围同上 |
| `o` | 用系统文件管理器打开（macOS `open` / Linux `xdg-open` / Windows `explorer`） |
| `r` | 重新扫描并刷新所有仓库状态 |
| `/` | 过滤搜索（匹配仓库名、路径、分支），`enter` 应用，`esc` 清除 |
| `q` | 退出 |

## 界面列

`REPO` 仓库名 · `BRANCH` 分支 · `DIRTY` 未提交文件数（含未跟踪） · `SYNC` `↑未推送 ↓落后`（`—` 表示无 upstream） · `LAST` 最后提交时间 · `STATUS` 状态图标：`○ clean` / `● dirty` / `↑ unpushed` / `↓ behind` / `↕ diverged` / `! error` · `PATH` 仓库完整路径（占满剩余宽度，表格铺满整个终端）

## 行为说明

- **全屏布局**：列表铺满整个终端窗口，底部一条状态栏：左侧是状态区（`/` 搜索时是输入框、push/pull/刷新进行中是 spinner 加动作名、完成后是结果提示，三者互斥），右侧是快捷键提示。
- **tree 视图**：`t` 在列表和树形视图间切换。树形视图按目录分组，目录行可折叠，并显示子树的聚合状态（总未提交数、↑↓ 汇总、最差状态）；对目录行执行 `p`/`P`/`o` 会作用于其下所有仓库。
- **操作反馈**：refresh / pull / push 带 spinner 动画，并保证至少约 0.8 秒的可见时间，快速完成时不会一闪而过。
- **配色**：使用 ANSI 标准色而非硬编码色值，自动跟随终端的配色主题。
- **push / pull 会挂起界面把终端交还给 git**：凭据提示、SSH 密码输入可以正常工作，命令结束后自动刷新该仓库状态。（这是 `tea.ExecProcess` 的行为：TUI 暂时退出、git 直接接管终端，结束后界面恢复。）
- **并发扫描**：状态获取用 8 个 worker 并发执行，界面先渲染、数据陆续刷新；单个仓库出错只影响那一行。
- **扫描规则**：跳过 `node_modules`、`vendor`、`dist`、`build`、`target`、`.venv` 等目录；发现 `.git` 后不再下钻，子模块和嵌套仓库不会重复出现。
- **符号链接**：跟随指向目录的链接（例如 `~/Code` 链接到其它磁盘的 link folder），并自动做环检测，不会死循环或重复扫描同一目录。
- **忙碌保护**：正在 push/pull 的仓库标记为 busy，期间不会对它发起新的操作。

## 开发

```sh
go test ./...     # 解析、扫描、UI 单元测试（含真实 git 仓库场景）
go vet ./...
```
