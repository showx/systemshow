# systemshow

[![GitHub](https://img.shields.io/badge/GitHub-showx%2Fsystemshow-blue)](https://github.com/showx/systemshow)

类似 Linux `systemctl` 的 systemd 服务查看与管理工具，用 Go 编写，**仅支持 Linux（systemd）**。

仓库地址：<https://github.com/showx/systemshow>

## 功能

- **服务采集**：读取所有 systemd 服务单元（状态、开机自启、描述）
- **开机自启**：列出 `enabled` / `enabled-runtime` 的服务
- **可启用列表**：列出当前 `disabled` 且未被 mask 的服务（可执行 `systemctl enable`）
- **TUI 可视化**：终端交互界面，默认展示开机自启服务
- **CLI 输出**：表格 / JSON，支持 `--watch` 持续监控
- **管理操作**：`enable` / `disable` 子命令（需 root 权限）

## 安装

```bash
go install github.com/showx/systemshow/cmd/systemshow@latest
```

或克隆仓库后本地安装：

```bash
git clone https://github.com/showx/systemshow.git
cd systemshow
go install ./cmd/systemshow
```

或在项目目录：

```bash
go build -o systemshow ./cmd/systemshow
```

## 用法

```bash
# 启动 TUI（默认视图：开机自启）
systemshow

# 列出所有服务
systemshow list

# 仅开机自启的服务
systemshow list --enabled

# 可启用的服务（当前 disabled，未被 mask）
systemshow list --can-enable

# 按名称过滤
systemshow list --name nginx

# 仅运行中
systemshow list --active

# JSON 输出
systemshow list -f json

# 统计摘要
systemshow stats

# 持续监控
systemshow stats -w --every 3s

# 启用/禁用开机自启（需 root）
sudo systemshow enable nginx
sudo systemshow disable redis-server
```

### TUI 快捷键

| 键 | 作用 |
|---|---|
| `q` / `Esc` | 退出 |
| `r` | 立即刷新 |
| `1` | 全部服务 |
| `2` | 开机自启 |
| `3` | 可启用 |
| `Tab` | 循环切换视图 |
| `↑` / `↓` | 浏览服务列表 |

## 字段说明

| 列 | 含义 |
|---|---|
| UNIT | 服务单元名（如 `nginx.service`） |
| ACTIVE | 运行状态（active / inactive / failed） |
| SUB | 子状态（running / dead / exited 等） |
| ENABLE | 启用状态（enabled / disabled / static / masked） |
| BOOT | 是否开机自启（yes = enabled 或 enabled-runtime） |
| CAN_ENABLE | 是否可执行 enable（disabled 且未 mask） |

## 架构

```
cmd/systemshow/          CLI 入口
internal/
  collector/             systemctl 采集（Linux build tag）
  analyzer/              统计聚合
  display/               表格 / JSON 输出
  manager/               enable / disable（Linux build tag）
  model/                 数据模型
  ui/                    Bubble Tea TUI
```

## 与 systemctl 的对应关系

| systemctl | systemshow |
|---|---|
| `systemctl list-unit-files --type=service` | `systemshow list` |
| `systemctl list-unit-files \| grep enabled` | `systemshow list --enabled` |
| 找出 disabled 可 enable 的服务 | `systemshow list --can-enable` |
| `systemctl enable nginx` | `sudo systemshow enable nginx` |
| `systemctl disable nginx` | `sudo systemshow disable nginx` |

## License

MIT
