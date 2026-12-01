# gh-get

从 GitHub Releases 安装 `.deb` 包的工具，原生支持 **GitHub 加速器镜像**和 **HTTP/SOCKS5 代理**，配置简单，国内网络友好。

灵感来自 [deb-get](https://github.com/wimpysworld/deb-get)，针对它的几个痛点重新设计：

| deb-get | gh-get |
|---|---|
| 包定义是 bash 脚本，约定繁多 | 极简 TOML 定义；也可以完全不写定义，直接 `gh-get install owner/repo` |
| 必须配置 GitHub PAT，否则频繁限流 | token 可选；ETag 缓存大幅减少 API 调用 |
| 下载不支持代理/加速器 | 镜像模板 + 代理是一等公民，失败自动回退直连 |
| 外部仓库、优先级覆盖机制复杂 | 一个配置文件 + 一个用户定义目录 |

## 安装

从 [Releases](https://github.com/goritcly/gh-get/releases) 下载 `.deb`：

```bash
sudo apt install ./gh-get_<version>_amd64.deb
```

或一键脚本（支持镜像）：

```bash
curl -fsSL https://raw.githubusercontent.com/goritcly/gh-get/main/install.sh | bash
# 走加速器：
curl -fsSL https://ghfast.top/https://raw.githubusercontent.com/goritcly/gh-get/main/install.sh | GH_GET_MIRROR_URL='https://ghfast.top/{url}' bash
```

## 快速开始

```bash
gh-get mirror test --auto     # 测速所有候选镜像，自动选最快的
gh-get install bat            # 内置定义，直接装
gh-get install sharkdp/fd     # 任意 GitHub 仓库，自动识别 .deb 资产
gh-get update                 # 检查已装包的新版本
gh-get upgrade                # 全部升级
```

安装任意仓库的三种写法：

```bash
gh-get install cli/cli
gh-get install cli/cli --tag v2.63.0
gh-get install https://github.com/cli/cli/releases/tag/v2.63.0
```

一个 release 里有多个 `.deb` 时会列出让你选，也可以用 glob 精确指定（支持 `{arch}`、`{version}`、`{x86_level}` 占位符）：

```bash
gh-get install gohugoio/hugo --asset 'hugo_extended_{version}_linux-{arch}.deb'
```

`{x86_level}` 会按本机 CPU 支持的 x86-64 微架构级别（v1–v4，读 `/proc/cpuinfo` 判定）从最高可用级别向下展开，自动选中能跑的最优变体。例如 mihomo 在支持 AVX2 的机器上装 `amd64-v3`，老 CPU 上自动落到 `amd64-v1`，无需手动挑选。

## 镜像与代理

配置文件：`~/.config/gh-get/config.toml`（root 运行时也可用 `/etc/gh-get/config.toml`）。

```toml
[github]
token = ""                        # 可选。API 限流时再配：gh-get config set github.token <PAT>

[mirror]
mode = "manual"                   # manual | off
url = "https://ghfast.top/{url}"  # {url} 占位符，兼容任意前缀式加速器
fallback = "direct"               # 镜像失败自动回退直连；none 则不回退

[proxy]
url = ""                          # http://127.0.0.1:7890 或 socks5://127.0.0.1:1080
```

常用命令：

```bash
gh-get mirror test            # 并发测速候选镜像 + 直连，报告延迟
gh-get mirror test --auto     # 自动把最快源写入配置
gh-get mirror set 'https://gh-proxy.com/{url}'
gh-get mirror off             # 关闭镜像
gh-get config set proxy.url http://127.0.0.1:7890
```

镜像只作用于下载；GitHub API 请求走 `proxy.url`（多数加速器不代理 `api.github.com`）。
环境变量 `GH_GET_TOKEN`、`GH_GET_MIRROR_URL`、`GH_GET_PROXY_URL` 可临时覆盖配置。

## 命令一览

```
install <name|owner/repo|URL>...   安装（--tag 锁版本，--asset 选资产）
upgrade [name...] [--dry-run]      升级 gh-get 装过的包
update                             检查更新并输出报告
list [--installed|--raw]           列出可用包 / 已装包
search <keyword>                   搜索包名、仓库、描述
show <name>                        来源、已装版本、最新版本、下载 URL
remove <name>... [--purge]         卸载并清理记录
clean [--all]                      清理 deb 下载缓存（--all 含 API 缓存）
mirror list|test|set               加速器管理
config show|get|set|path           配置管理
completion bash|zsh|fish           生成 shell 补全
```

## 内置包

bat、fd、ripgrep、gh、git-delta、hugo、caddy、hyperfine、hexyl、vivid、bottom、du-dust、git-cliff、watchexec、goreleaser、pastel、diskus、onefetch、mihomo。

每个定义都对照真实 release 资产做过匹配校验（`GH_GET_TEST_NETWORK=1 go test ./internal/pkgdef -run Live`）。

## 自定义包定义

放一个 TOML 到 `~/.config/gh-get/packages/<name>.toml`，同名覆盖内置定义：

```toml
name = "mytool"
repo = "owner/mytool"
asset = "mytool_{version}_{arch}.deb"   # 可选，glob；不写则自动匹配本机架构的 .deb
description = "一句话描述"               # 可选
```

`asset` 也可以写成有序数组，按顺序尝试、第一个匹配到资产的模式生效，适合"先试最优变体、再回退基础版"：

```toml
name = "mihomo"
repo = "MetaCubeX/mihomo"
asset = [
  "mihomo-linux-{arch}-{x86_level}-v{version}.deb",  # 先按 CPU 级别选 v3/v2/v1 变体
  "mihomo-linux-{arch}-v{version}.deb",              # 非 amd64 或无变体时回退基础版
]
```

不想写定义？直接 `gh-get install owner/mytool` 即可，装完同样能被 `update`/`upgrade` 管理。

## 工作原理与文件位置

- 下载：镜像 → 直连回退链，每源 3 次重试，支持断点续传；完成后 `apt-get install ./x.deb` 自动解决依赖
- 版本比较：`dpkg --compare-versions`，正确处理 epoch/revision
- 状态：`/var/lib/gh-get/state.json`（root）或 `~/.local/share/gh-get/state.json`（普通用户，安装步骤自动 sudo）
- 缓存：`/var/cache/gh-get/` 或 `~/.cache/gh-get/`（deb 文件 + API ETag 缓存）
- 安全：仅 HTTPS；资产 URL 限定 github.com；资产文件名做路径清洗；release 带 checksums 时的校验在路线图中

## 开发

```bash
go test ./...                                    # 单元测试
GOOS=linux GOARCH=amd64 go build ./cmd/gh-get    # 交叉编译
# 容器集成测试（需要 Docker）：
docker run --rm -v "$PWD/dist:/gh-get:ro" debian:stable-slim \
  bash -c 'apt-get update && apt-get install -y ca-certificates && /gh-get/gh-get-linux-amd64 install bat'
```

发布：打 `v*` tag 推送后，GitHub Actions 自动构建 amd64/arm64 并用 nfpm 打包 `.deb` 发布到 Releases。