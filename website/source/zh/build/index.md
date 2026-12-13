---
title: "构建插件"
description: "用标准清单、技能和 MCP 配置构建可移植插件包。"
canonicalId: "page:build:index"
section: "build"
locale: "zh"
generated: false
translationRequired: true
localeDisposition: "current-translation"
---

# 构建插件

Agent Plugins 1.0 包是包含根目录 `plugin.json` 及技能、MCP 配置或两者的文件夹。
先选择足以解决用户任务的最小组件：技能提供操作说明，MCP 提供工具连接。

## 可用性 {#availability}

自 [0.1.114](https://github.com/777genius/universal-agent-plugins/releases/tag/agentplugins-v0.1.114) 起，
稳定版原生 CLI 包含 `agentplugins author`，当前[版本](https://github.com/777genius/universal-agent-plugins/releases/latest)也包含该命令；
npm 包 `universal-agent-plugins` 同样包含。Homebrew 和其他包管理器渠道可能滞后，
请用 `agentplugins version` 和 `agentplugins author --help` 确认已安装的 CLI。
在 Intel macOS 上，创作功能需要 0.1.117 或更高版本；更早的版本在该平台上会以安全方式拒绝运行。

您可以手动编写文件，也可以使用 `author` 生成骨架、执行静态检查和显式 MCP 运行循环。
静态检查通过不证明客户端已激活或服务连接正常。

## 手动编写一个小包

创建目录：

```text
review-helper/
  plugin.json
  skills/
    review-docs/
      SKILL.md
```

在 `plugin.json` 中记录包身份：

```json
{
  "$schema": "https://agent-plugins.org/schemas/1.0.0/plugin.schema.json",
  "name": "review-helper",
  "version": "0.1.0",
  "description": "审查文档变更的清晰度和证据"
}
```

在 `skills/review-docs/SKILL.md` 中写入：

```markdown
---
name: review-docs
description: 审查文档的清晰度和证据时使用。
---

# 审查文档

明确读者和任务。检查每条命令的输入与效果。
区分已验证行为、前提条件和未经测试的断言。
报告问题的位置，并建议修改文字。
```

安装已发布的管理器，再验证和预览：

```bash
npm install -g universal-agent-plugins
agentplugins validate ./review-helper
agentplugins add ./review-helper --target codex --dry-run
```

检查计划后按[使用插件](../use/install)应用安装。[目录结构](./layout)说明各文件的职责。

## 使用 CLI 生成骨架

使用已安装的 CLI，在不存在的目标目录中创建包：

```bash
agentplugins author --help
agentplugins author init ./review-helper --template skill --name review-helper
```

在另一个工作目录创建教程包。下面各节列出每种包所需的模板参数。

## 选择模板

| 需求 | 指南 | 必需参数 |
| --- | --- | --- |
| 可重复执行的操作说明 | [独立技能](./skill) | `--template skill` |
| 连接现有服务 | [远程 MCP](./mcp-remote) | `--template mcp-remote --url <endpoint>` |
| 本地 Node MCP 进程 | [Stdio MCP](./mcp-stdio) | `--template mcp-stdio --runtime node` |
| 将操作说明与工具结合 | [混合包](./hybrid) | `--template hybrid --mcp-template <choice>`，加上该 MCP 模板参数 |

独立技能包也包含根目录 `plugin.json`。从其他仓库安装独立技能属于另一条[安装器流程](../use/install#install-agent-skills)。

## 按顺序创作与检查

1. 在不存在的目标目录创建包，再编辑生成的文件。
2. 对同一个包根目录运行 [validate、inspect 和静态 test](./checks)。
3. 使用 compat 检查目标客户端，并查看 doctor 证据。
4. MCP 运行行为另行通过显式执行 `author test` 或 `author dev` 评估。
5. 将包和证据[交付给安装器](./handoff)。

CLI 还提供基于锁文件的 bootstrap、持续 dev、JSON normalize 和显式 Claude MCP `import native`。
请参阅[检查](./checks)与 [stdio MCP](./mcp-stdio)。当前创作命令不提供客户端投影、包导出或发布。
客户端专用钩子与可移植技能和 MCP 组件仍是不同的能力。
