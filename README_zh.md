# todo-cli

一个帮助开发者追踪代码库中 TODO 注释的命令行工具——带**时间维度**。

与 `grep TODO` 或 IDE 高亮不同，todo-cli 告诉你一个 TODO *已经存在了多久*，以及*你的技术债务是否在增长*。

## 工作原理

一次性安装 git hook，之后每次 commit 自动显示快照 banner：

```
┌─ TODO Snapshot ──────────────────────────────┐
│  +2 new   47 total   FIXME:12   oldest: 83d  │
└──────────────────────────────────────────────┘
```

不需要记得手动运行。工具寄生于你已有的 `git commit` 习惯中。

## 安装

从 [Releases](https://github.com/abelzyp/todo-cli/releases) 下载预编译二进制，或从源码构建：

```bash
git clone https://github.com/abelzyp/todo-cli.git
cd todo-cli
go build -o todo .
mv todo /usr/local/bin/
```

## 快速开始

```bash
# 立刻扫描代码库
todo scan

# 安装 git hook（一次性操作）
todo install-hooks

# 此后每次 git commit 都会自动显示快照

# 查看最近几次 commit 的债务变化趋势
todo trend
```

## 命令说明

### `todo scan [dir]`

扫描 TODO 注释，默认扫描当前目录。

```bash
todo scan                        # 扫描当前目录
todo scan ./src                  # 扫描指定目录
todo scan --type FIXME           # 按类型过滤
todo scan --age 30               # 只显示存活 >= 30 天的条目
todo scan --format json          # 机器可读的 JSON 输出
```

**支持的类型：** `TODO`、`FIXME`、`HACK`、`XXX`

**支持的语言：** Go、JavaScript、TypeScript、Python、Ruby、Java、C、C++、Rust、Shell、YAML、SQL 等。

**输出示例：**

```
main.go
  12   TODO [5d]   发布前重构这里
  34   FIXME       Windows 下有 bug

internal/parser/parser.go
  89   HACK [83d]  Unicode 边界情况的临时绕过方案

3 item(s) found
```

### `todo trend [dir]`

显示最近几次 commit 中 TODO 数量的变化趋势。

```bash
todo trend                       # 最近 30 次 commit
todo trend --last 10             # 最近 10 次
todo trend --reset               # 清空快照历史
```

**输出示例：**

```
  47 │█ █ █ █ █ █ █ █ █ █
     │█ █ █ █ █ █ █ █ █ █
     │█ █ █ █ █ █ █ █ █ █
   0 │
     └────────────────────
      a b c d e f g h i j
      45 45 46 46 47 47 47 47 47 47
```

### `todo install-hooks`

在当前 git 仓库安装 `post-commit` hook，每次 commit 后自动执行 `todo _snapshot`。

```bash
todo install-hooks               # 安装
todo uninstall-hooks             # 卸载
```

如果已存在 `post-commit` hook，todo-cli 会追加到文件末尾，而不是覆盖它。

## CI 集成

使用 `--format json` 配合 `--type FIXME`，在引入新 FIXME 时让 CI 失败：

```bash
# 在 CI 脚本中
count=$(todo scan --type FIXME --format json | jq 'length')
if [ "$count" -gt 0 ]; then
  echo "发现 $count 个 FIXME，请在合并前解决。"
  exit 1
fi
```

## 设计理念

- **零配置启动** — 开箱即用，配置文件是可选增强，不是前提
- **寄生，而非替代** — 嵌入 git 工作流，不需要记得手动运行
- **可见性，而非强制** — 让你看到债务在增长，不强迫你立刻修复
- **时间维度是核心差异化** — `rg TODO` 告诉你现在有什么；todo-cli 告诉你那个 TODO 已经在那里 83 天了

## 从源码构建

需要 Go 1.22+。

```bash
go build -o todo .
```

交叉编译：

```bash
GOOS=linux GOARCH=amd64 go build -o todo-linux .
GOOS=darwin GOARCH=arm64 go build -o todo-darwin-arm64 .
```

## 许可证

MIT
