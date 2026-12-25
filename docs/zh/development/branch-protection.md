---
description: "为 main 和发布标签开启的 GitHub 设置，使 CI 和审查没见过的东西不会进入发布。"
---

# 保护 main 和发布 {#protecting-main-and-releases}

本页列出让未测试代码不进入发布的 GitHub 设置：`main` 分支的规则集、发布标签的规则集，以及发布签名密钥应放在哪里。面向仓库维护者。

它们依赖的工作流在 `.github/workflows`：`ci.yml`（每次向 `main` 推送和每个 pull request）、`release.yml`（每个 `v*` 标签）和 `docs.yml`（每次向 `main` 推送且改动 `docs/` 时把本站发布到 GitHub Pages）。

这些是 GitHub 设置，在仓库 **Settings** 中做一次。目前尚未开启；待下面每个 CI 作业在 `main` 上至少通过一次后开启。

## `main` 的规则集 {#a-ruleset-for-main}

**Settings → Rules → Rulesets → New branch ruleset**，目标 `main`：

- [ ] **Restrict deletions** 和 **Block force pushes**。
- [ ] **Require a pull request before merging**：有第二位维护者时要求一个批准；推送新提交时撤销批准。
- [ ] **Require status checks to pass**，并开启 **Require branches to be up to date**。检查项按各 CI 作业显示的名称：
  - *Frontend builds and matches the committed bundle*
  - *Go vet, static analysis and tests*
  - *Installer and menu behave*
  - *Clean install on …*：矩阵中的每一项
  - *Upgrade from every earlier release (PostgreSQL)*
  - *Update from … by installer*、*by panel*、*by menu*：每一项
  - *Panel and node across releases …*：每一项
- [ ] **Require linear history**。
- [ ] Bypass：无。所有者也像其他人一样经 pull request 合并；热修复亦然。

## `dev-latest` 之前的相同检查 {#the-same-checks-before-dev-latest}

在 `.github/workflows/ci.yml` 中，`dev-release` 作业在 `needs` 下列出它等待的内容：目前为 `go`、`frontend`、`installer` 和 `install-matrix`。待 `upgrade`、`upgrade-postgres` 和 `node-compat` 跑绿后添加它们，使开发渠道只带也通过了升级测试的构建。

## 发布标签的规则集 {#a-ruleset-for-release-tags}

**New tag ruleset**，目标 `v*`：

- [ ] 对维护者 **Restrict creations**，并 **Restrict updates** 和 **Restrict deletions**。已发布的标签永不移动。

发布工作流还会拒绝其提交未在 `main` 上通过 CI 的标签（见[发布清单](./release-checklist)）。

## 签名密钥 {#the-signing-key}

目前 `release.yml` 和 `dev-release` 作业把 `WUI_SIGNING_KEY` 作为仓库 secret 读取，公钥部分作为仓库变量 `WUI_SIGNING_PUBLIC_KEY`，编进每个二进制。

- [ ] 把 `WUI_SIGNING_KEY` 从仓库 secret 移入名为 `release` 的 **environment**，设置 **Required reviewers**，并把 **Deployment branches and tags** 限制为 `v*` 标签；在 release 作业上设 `environment: release`。这样其他任何 ref 上的工作流运行都读不到该密钥。
- [ ] `dev-release` 用同一密钥签名：给它同一 environment，或为开发构建单独配一个密钥。
