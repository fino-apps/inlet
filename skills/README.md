# Fino skills

[fino](fino/SKILL.md) 默认位于 `skills/fino/`，覆盖项目契约、代码归属、实现、构建和发布。其他内置技能随脚手架复制到 `skills/.optional/`。`.agents/skills` 和 `.claude/skills` 都指向 `skills/`。

## 启用备选技能

在项目根目录将所需技能的完整目录移到 `skills/` 下。例如启用 Playwright：

```bash
mv skills/.optional/playwright skills/
```

保留目录内的脚本、数据、引用和许可证。已有同名目录时，先核对项目定制，再决定是否合并。移动后从 `skills/playwright/SKILL.md` 查看说明，也可以在 Codex 请求中使用 `$playwright`。浏览器自动化仅在明确要求时执行。

`/skills/.optional/` 是 Git 忽略规则。助手是否扫描隐藏目录取决于客户端。

## 备选技能

| Skill | 推荐 | 用途与调用示例 | 依赖 | 来源 |
|---|---|---|---|---|
| [karpathy-guidelines](.optional/karpathy-guidelines/SKILL.md) | **通用推荐** | 通用代码编写、审查和重构，强调最小改动和可验证结果；`$karpathy-guidelines 审查这次重构` | 无额外依赖 | [Multica](https://github.com/multica-ai/andrej-karpathy-skills/tree/2c606141936f1eeef17fa3043a72095b4765b9c2/skills/karpathy-guidelines)，MIT |
| [fino-desktop](.optional/fino-desktop/SKILL.md) | 按需 | Fino 应用的 macOS 接入、图标和打包；`$fino-desktop 构建 macOS 桌面版` | MyGo、Go、Node.js、Xcode Command Line Tools | Fino |
| [fino-frontend](.optional/fino-frontend/SKILL.md) | 前端开发推荐 | 按紧凑工具型基线构建和优化 Fino 业务前端（外壳、语义主题、列表、弹窗、详情与窄窗口交互）；`$fino-frontend 优化技能列表和弹窗交互` | 无额外依赖 | Fino |
| [frontend-design](.optional/frontend-design/SKILL.md) | 前端设计推荐 | 业务页面布局、交互和视觉设计；`$frontend-design 优化订单列表和空状态` | 按项目需要 | [Anthropic](https://github.com/anthropics/skills/tree/main/skills/frontend-design)，业务界面适配 |
| [web-design-guidelines](.optional/web-design-guidelines/SKILL.md) | UI 审查推荐 | UI 实现与无障碍审查；`$web-design-guidelines 审查订单页面的表单和键盘交互` | 按项目需要 | [Vercel skill](https://github.com/vercel-labs/agent-skills/tree/main/skills/web-design-guidelines) / [界面规则](https://github.com/vercel-labs/web-interface-guidelines)，附离线快照 |
| [vercel-react-best-practices](.optional/vercel-react-best-practices/SKILL.md) | React 项目推荐 | 请求、包体积和 React 渲染性能；`$vercel-react-best-practices 排查筛选输入卡顿` | 按项目需要 | [Vercel](https://github.com/vercel-labs/agent-skills/tree/main/skills/react-best-practices)，React/Vite 客户端适配 |
| [playwright](.optional/playwright/SKILL.md) | 浏览器验收推荐 | 浏览器操作、截图和 UI 流程验证；`$playwright 验证筛选和详情返回流程` | Node.js、npm/npx | [OpenAI](https://github.com/openai/skills/tree/main/skills/.curated/playwright)，含 [Microsoft](https://github.com/microsoft/playwright-cli/tree/main/skills/playwright-cli) 材料 |
| [gh-fix-ci](.optional/gh-fix-ci/SKILL.md) | 按需 | GitHub Actions 失败诊断与修复；`$gh-fix-ci 检查 PR 123 的失败原因` | Python 3、已认证的 `gh` | [OpenAI](https://github.com/openai/skills/tree/main/skills/.curated/gh-fix-ci) |
| [security-best-practices](.optional/security-best-practices/SKILL.md) | 安全审查推荐 | Go、JS/TS 的安全审查与安全默认值；`$security-best-practices 审查上传鉴权与输入校验` | 按项目需要 | [OpenAI](https://github.com/openai/skills/tree/main/skills/.curated/security-best-practices)，精简到项目常用栈 |
| [security-threat-model](.optional/security-threat-model/SKILL.md) | 按需 | 资产、信任边界、攻击路径与控制措施；`$security-threat-model 分析登录和文件上传流程` | 按项目需要 | [OpenAI](https://github.com/openai/skills/tree/main/skills/.curated/security-threat-model) |
| [ui-ux-pro-max](.optional/ui-ux-pro-max/SKILL.md) | 按需 | 新产品的风格、配色、字体和设计系统；`$ui-ux-pro-max 为运营后台探索设计方向` | Python 3，标准库；已有主题优先复用 | [Next Level Builder](https://github.com/nextlevelbuilder/ui-ux-pro-max-skill)，MIT |
| [gh-address-comments](.optional/gh-address-comments/SKILL.md) | 按需 | 读取并处理 PR 审查意见；`$gh-address-comments 修复当前 PR 的未解决意见` | Python 3、已认证的 `gh`、关联 PR | [OpenAI](https://github.com/openai/skills/tree/main/skills/.curated/gh-address-comments)，Apache-2.0 |
| [doc-coauthoring](.optional/doc-coauthoring/SKILL.md) | 按需 | RFC、技术方案和架构决策；`$doc-coauthoring 编写订单服务拆分方案` | 本地 Markdown 即可，连接器可选 | [Anthropic](https://github.com/anthropics/skills/tree/main/skills/doc-coauthoring)，Apache-2.0 |
| [accessibility](.optional/accessibility/SKILL.md) | 按需 | 深入无障碍审查；`$accessibility 审查弹窗焦点和表单错误提示` | 实测需浏览器；Lighthouse/axe 可选 | [web-quality-skills](https://github.com/addyosmani/web-quality-skills)，社区项目，MIT |
| [performance](.optional/performance/SKILL.md) | 按需 | 加载、图片、字体、网络和浏览器性能；`$performance 排查首页加载缓慢` | 实测需浏览器和性能工具；DevTools MCP 可选 | [web-quality-skills](https://github.com/addyosmani/web-quality-skills)，社区项目，MIT |

第三方版本、许可和本地适配见各技能目录的 `NOTICE.txt` 与 `LICENSE.txt`。

## 补装与更新

在已有项目根目录运行 `fino create skills --output=.`，补齐内置文件和两个助手链接。默认保留已有文件，`--force` 覆盖同路径的内置文件。旧项目已放在 `skills/` 顶层的技能由项目自行保留或移入 `skills/.optional/`。补装也会恢复备选目录中缺失的模板文件，包括已经移到顶层的技能。
