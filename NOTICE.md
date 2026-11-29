# NOTICE — 二次开发声明 / Derivative Work Notice

本文件是本仓库的**修改声明**，按 GNU AGPL-3.0 第 5 条（"prominently mark modified versions"）的要求，
明确标注本仓库与上游项目的关系、修改内容与修改时间。README 中的同名章节是本文件的摘要。

---

## 1. 上游项目与作者

| 项目 | 说明 |
| --- | --- |
| **本仓库** | **VulnHunter**（二次开发版本 / modified derivative） |
| **直接上游** | [`BaaRai/ARTEX`](https://github.com/BaaRai/ARTEX) —— ARTEX 的英文翻译分支 |
| **基线版本** | `BaaRai/ARTEX` `main` @ commit `65045ef`（2026-11-18） |
| **原始项目** | **ARTEX** — 作者 [Autumn-27](https://github.com/Autumn-27)，原始仓库目前已不公开，故链接指向作者主页 |
| **上游许可证** | **GNU AGPL-3.0**（`LICENSE` 文件为上游原文，未作任何删改） |

> 本项目**不是** ARTEX 的官方版本，也**不是**由 Autumn-27 或 BaaRai 维护、背书或授权的分支。
> 本仓库的维护者不是上游代码的作者，仅对下表中列出的本地修改负责。

---

## 2. 本地修改内容

修改发生时间：**2026-11-19 至 2026-11-29**。以下为改动分类，逐条细节见 [`CHANGELOG.md`](CHANGELOG.md)。

### 2.1 品牌与标识重命名（改动面最大，属机械替换）

- 项目名 `ARTEX` → `VulnHunter`：二进文件名、Go module 路径、CLI 命令、日志前缀、Web UI 文案、
  `web/` 前端组件与路由文案、`extension/` 浏览器扩展标题、Docker 构建参数、release 产物命名。
- 环境变量前缀 `ARTEX_*` → `VH_*`（保留部分兼容读取，详见 `config`）。
- 仓库地址引用统一指向本仓库 `llpp666/vulnhunter`（含 `server/update_check.go` 的更新检查地址、
  README 徽章、`SECURITY.md` 的报告入口）。

### 2.2 引擎与"漏洞挖掘纪律"层

- 红线约束（red-line constraints）与不可信输入提示词 lint：新增 `agent/constraints_redline_test.go`、
  `agent/untrusted_prompt_lint_test.go`。
- 运行结果记账：新增 `agent/runoutcome.go`、`agent/runoutcome_test.go`。
- 规划器错误重试、空流保护、日志 UTF-8 净化：
  新增 `server/planner_error_retry_test.go`、`server/empty_stream_guard.go` 及其测试、
  `server/logsink_utf8_test.go`。
- 技能清单：新增 `server/skilllisting.go` 及测试。
- 工具前缀策略：新增 `intercept/tool_prefix_test.go`。
- 引擎停滞检测：新增 `server/engine_stall_test.go`。

### 2.3 工程与部署

- 新增 `cmd/vulnhunter/`（本分支的命令入口）、`cmd/dbq/`（数据库查询小工具）。
- 前端侧栏/导航与任务详情页文案、字段调整（`web/src/navigation/`、`web/src/app/(main)/function/tasks/detail/`）。
- Windows 自包含部署脚本与文档（不在源码树内，属本地部署目录，未提交）。

### 2.4 规模参考

- 相对基线 `65045ef`：**443 个文件变更，+5375 / −4960 行**。
- 其中绝大多数为上述机械重命名；功能性新增约 4000 余行（含测试）。

任何人都可以用以下命令核对全部差异（需先添加上游远端）：

```bash
git remote add upstream https://github.com/BaaRai/ARTEX.git
git fetch upstream
git diff upstream/main..HEAD --stat
```

---

## 3. 明确保留、未改动的部分

- `LICENSE`：AGPL-3.0 全文，逐字保留（含 "How to Apply These Terms" 段落）。
- 源文件中的上游版权头、`AUTHORS`/`.mailmap` 等署名信息。
- `CHANGELOG.md` 中上游已有的全部历史条目（本地新增条目追加在 `Unreleased`/新版本段）。
- 第三方依赖各自的开源许可证（Go module 与 npm 依赖，见 `go.mod` / `web/package.json`）。
- README 中的上游署名、原始作者链接与 "References and prior art" 一节。

---

## 4. 名称与商标

`VulnHunter` 这一名称仅用于区分本修改分支，不代表上游作者的认可或关联。`ARTEX` 名称及相关标识的
权利归原作者所有；本仓库对上游名称的使用仅为指明来源（nominative use）。

---

## 5. 无担保与合法使用

> 本节是摘要。**完整免责声明见 [`DISCLAIMER.md`](DISCLAIMER.md)**，其条款与本节共同适用。

- **无担保**：依 AGPL-3.0 第 15、16 条，本软件按"原样"提供，不附带任何明示或默示担保，
  包括但不限于适销性、特定用途适用性与不侵权担保。上游缺陷与本分支引入的缺陷，均由使用者自行承担风险。
- **网络服务条款**：若你修改本软件并以网络服务形式提供给他人使用，AGPL-3.0 第 13 条要求你向这些
  用户提供对应的完整源代码。
- **合法使用**：VulnHunter 是攻击性安全工具。**仅可**用于你拥有所有权的系统，或已获得书面明确授权的
  测试目标（自有实验环境、本单位资产、或漏洞赏金/披露计划公开范围内的目标）。
  未经授权对任何系统进行扫描、探测或攻击，可能违反《中华人民共和国网络安全法》《刑法》第 285/286 条
  及所在司法辖区的法律，由此产生的一切后果由使用者自负，本仓库维护者不承担任何责任。

---

## 6. 联系方式

- 问题与缺陷：本仓库 Issues
- 安全问题：见 [`SECURITY.md`](SECURITY.md)（请勿公开提交可利用细节）
- 上游相关问题：请提交至 [`BaaRai/ARTEX`](https://github.com/BaaRai/ARTEX) 或联系原作者 Autumn-27

---

*Last updated: 2026-11-29*
