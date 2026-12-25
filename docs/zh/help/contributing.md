---
description: "如何从源码构建 W-UI、本地运行、运行 CI 同样的测试、翻译它，并提交改动。"
---

# 参与贡献 {#contributing}

W-UI 是开源的，欢迎改动：代码、翻译和文档。本页说明如何从源码构建面板、在自己机器上运行、运行 CI 所运行的测试，并以 pull request 提交改动。代码如何组织请先读[架构](/zh/development/architecture)。

## 您需要什么 {#what-you-need}

- Git。
- Go，版本见 `go.mod`（`go` 和 `toolchain` 行）。
- Node.js 22 或更高，用于 Web 界面和文档。
- Linux，用于真正运行隧道和限制执行。面板本身可在任何系统上构建和运行。

## 构建 {#build}

Web 界面嵌入在二进制中，因此先构建它：

```bash
git clone https://github.com/AbolfazlTafakori/w-ui
cd w-ui/web && npm ci && npx vite build && cd ..
CGO_ENABLED=0 go build -o wui ./cmd/wui
```

未带 Web 界面构建的二进制会记录 `frontend placeholder embedded; run npm run build in web/ and rebuild`。

从别的系统为 Linux 服务器构建：

```bash
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -o wui-linux-amd64 ./cmd/wui
```

arm64 服务器用 `GOARCH=arm64`。这样构建的版本不带发布签名密钥，因此其 **更新** 按钮拒绝更新；服务器上的 `w-ui update` 仍可用。

## 本地运行 {#run-locally}

```bash
WUI_DATA_DIR=./data WUI_LISTEN=127.0.0.1:2096 ./wui
```

以空数据库首次启动时日志打印 `created first admin account; this password is shown once`。记下密码。

在没有 nftables 的机器上，面板运行时报告限制执行不可用：所有页面可用，限制会记录但不应用。

要热重载 Web 界面，在 `web/` 中运行 `npm run dev`。它把 `/api` 代理到 `127.0.0.1:2096` 上的二进制。

## 测试 {#test}

提交改动前运行 CI 运行的内容：

```bash
gofmt -l cmd internal tools        # must print nothing
go vet ./...
go test ./...
bash scripts/coverage-floor.sh
bash scripts/test-install-questions.sh install.sh
bash scripts/test-install-output.sh install.sh
cd web && npm run lint && npm test
```

CI 还运行 `staticcheck`、`govulncheck`、`go test -race -short`、针对 PostgreSQL 的测试、八个发行版上的全新安装、从更早版本的升级，以及跨版本的面板与节点兼容性。完整列表见[发布清单](/zh/development/release-checklist)。

部分测试与金标文件比较（API 路由表、模型 JSON、完整 API 响应）。若您的改动本就要改变它们，用 `-update` 重跑测试并审查差异；绝不要只为让失败测试通过而重新生成金标文件。

## 提交改动 {#send-a-change}

1. Fork 仓库并创建分支。
2. 每个 pull request 只做一项改动，新行为带测试。
3. 向 `main` 开 pull request，说明改了什么、为什么、如何测试。
4. 提交信息按日志风格写：一句话说明改动为运营者做了什么。
5. 审查前 CI 必须通过。

## 翻译 {#translate}

面板文本在 `internal/i18n/locales/`：`en.json` 是源文件，`fa.json`、`ru.json`、`tr.json` 和 `zh.json` 是译文。在每个文件的相同位置添加或修正键。

## 文档 {#documentation}

本站即 `docs/`，用 VitePress 构建：英文在根目录，波斯语在 `fa/` 下。预览：

```bash
cd docs && npm ci && npm run dev
```

每个页面都有英文、波斯语、俄语、土耳其语和中文版本，并列在 `docs/.vitepress/config.mjs` 的侧边栏中。当某页在其中任一语言中缺失或不在侧边栏中，以及开发页面提到不存在的文件时，一个 Go 测试会失败。提交改动前在 `docs/` 中运行 `npm run build`。
