---
description: "W-UI 版本如何发布：先让 main 全绿，在 dev-latest 上浸泡，只有该提交的 CI 通过后才打标签，以及发布后要检查什么。"
---

# 发布清单 {#release-checklist}

本页是维护者发布 W-UI 的清单，按顺序：必须先写好什么、哪些 CI 作业须为绿、在 `dev-latest` 构建上浸泡、推送标签，以及发布后检查什么。工作流为 `.github/workflows/ci.yml` 和 `.github/workflows/release.yml`。

一次发布会到达每台在面板中按 **更新**、运行 `w-ui update` 或全新安装的服务器。本清单上没有任何一项是可选的。

## 1. 打任何标签之前 {#_1-before-anything-is-tagged}

- [ ] **CHANGELOG**：一个 `## [X.Y.Z] — YYYY-MM-DD` 小节写明改动，归在 *Added*、*Fixed*、*Changed*、*Deprecated*、*Removed* 或 *Updating* 下。没有它发布工作流拒绝标签，其文本即发布说明。运营者必须手动做的事（更新顺序、需自行更新的节点）用直白的话写在 *Updating* 下。
- [ ] CHANGELOG 底部 `[X.Y.Z]` 的比较链接，且 `[Unreleased]` 前移。
- [ ] `docs/reference/w-ui.md` 和 `docs/fa/reference/w-ui.md` 中菜单横幅里显示的版本。
- [ ] 运营者能看到的任何内容都有英文、波斯语、俄语、土耳其语和中文文档；任何新消息写进 `docs/reference/errors.md`（测试检查每条记录的消息都在源码中存在）。
- [ ] API、设置、链接或 CLI 改动遵循[弃用政策](./deprecation-policy)。

## 2. main 全绿 {#_2-main-is-green}

- [ ] 该提交以及一个空的 `W-UI X.Y.Z` 提交已在 `main` 上并推送。
- [ ] **该提交上每个 CI 作业都是绿的**：前端（`npm run lint`、`npm test`、构建）、Go（gofmt、vet、staticcheck、govulncheck、`scripts/coverage-floor.sh`、`go test -race -short`、针对 SQLite 和 PostgreSQL 的完整 `go test`，以及 amd64 和 arm64 交叉编译）、安装程序（`bash -n`、`scripts/test-install-questions.sh`、`scripts/test-install-output.sh`、shellcheck）、各发行版全新安装、升级作业（安装程序、面板按钮和菜单，从上一版本和 v1.1.0）、从每个更早版本的 PostgreSQL 升级，以及面板与节点兼容性作业。
- [ ] 曾失败又靠重新生成金标文件或夹具“修好”的测试要再看一遍：金标文件（`internal/api/testdata/routes.golden`、`cmd/wui/testdata/contract/`）只在改动本身即目的时才变化。

## 3. 在 dev-latest 上浸泡 {#_3-a-soak-on-dev-latest}

`dev-latest` 预发布版由每次向 `main` 的绿色推送重建。打标签前：

- [ ] 在运行上一版本的测试服务器上：`w-ui` → 3, **Update to the dev channel (latest commit)**。面板恢复，客户在升级作业报告的时间内保持或重新连接，链接有应答。
- [ ] 每类各一个客户能连接：WireGuard、AmneziaWG、OpenVPN、OpenConnect、IKEv2、L2TP/IPsec 和 PPTP。
- [ ] 带节点时：面板能到达每个节点，在面板上添加的客户出现在节点上。

## 4. 标签 {#_4-the-tag}

```bash
git tag -a vX.Y.Z -m "W-UI X.Y.Z"
```

```bash
git push origin vX.Y.Z
```

仅在第 2 步全绿后。发布工作流仍会检查：其首个作业等待 `main` 上恰为被打标签提交的 CI 结束，每 30 秒查看一次，最长 30 分钟，除非以绿色结束否则什么都不构建。若以红色结束、从未运行，或等待耗尽时仍在进行，发布停止；CI 变绿后从 Actions 标签页重跑工作流。之后它从源码重建前端，再跑 `go test ./...`，构建两个内置公钥的二进制并签名，从 CHANGELOG 小节取发布说明并发布。没有签名密钥它拒绝发布。

- [ ] 发布含八个文件：`wui-linux-amd64` 和 `wui-linux-arm64`、各带一个 `.sig`、`SHA256SUMS`、`install.sh`、`w-ui.sh`、`update.sh`。

## 5. 发布之后 {#_5-after-it-is-out}

- [ ] 在上一版本的服务器上，面板提示更新并能安装。
- [ ] 公告发布，如有 *Updating* 小节一并公告。
- [ ] 添加其升级夹具：`scripts/upgrade/make-fixtures.sh vX.Y.Z`，从 `cmd/wui/upgrade_test.go` 的 `newSinceNewestFixture` 中移除相应条目，并把升级作业的起始版本前移。
- [ ] 已发布的标签永不移动或删除。错误以 X.Y.Z+1 发布。

## 不发布地测试发布防护 {#testing-the-release-guard-without-releasing}

发布工作流最先运行的检查可手动运行；它只读取：

```bash
GITHUB_TOKEN=<a token that can read Actions> go run ./tools/release ci-passed -repo AbolfazlTafakori/w-ui -sha "$(git rev-parse HEAD)"
```

CI 仍在进行时它会等待（`-every`、`-timeout`），然后打印绿色运行或说明为何没有。其测试（`go test ./tools/release`）覆盖绿色运行、红色运行、仍在运行而后变绿或变红、超时、重跑、其他分支和其他提交，并检查 `release.yml` 会等待它、没有签名密钥时失败。
