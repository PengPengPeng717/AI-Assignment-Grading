# 命令

## Superpowers：核心 Skills（重点）

- `using-superpowers`：总流程约束入口（建议每次会话默认遵循）
- `brainstorming`：需求澄清、方案比较、设计确认
- `writing-plans`：把设计/规格拆成可执行 implementation plan
- `executing-plans`：在当前会话按计划顺序执行
- `subagent-driven-development`：多子代理并行执行任务
- `test-driven-development`：严格 TDD（先红后绿再重构）
- `systematic-debugging`：系统化排障（复现-定位-修复-回归）
- `verification-before-completion`：完成前证据化验证
- `requesting-code-review`：请求代码审查
- `finishing-a-development-branch`：开发分支收尾决策（PR/合并/清理）

## OpenSpec：核心命令（重点）

- `/opsx:propose <change-name>`：创建变更并生成 proposal/design/tasks/specs
- `/opsx:apply <change-name>`：按 OpenSpec 任务实现（你现在通常跳过）
- `/opsx:explore [change-name]`：探索讨论模式（不实现代码）
- `/opsx:archive-change <change-name>`：归档已完成变更

# 流程

## 需求明确

### 发送一句话模糊需求，让 AI 初步拆解

```JSON
我有一个项目需求，只有大概描述，麻烦你帮我逐步完善成完整的业务需求文档（PRD），全程只讲业务，不要任何技术内容。 我的大概需求：【我要做一个*****工具，能******】 第一步：请你先拆解这个需求，列出核心功能模块、用户角色，不用细化，先搭框架
```

### 让 AI 补全每个模块的细节（生成完整 PRD）

```JSON
基于你拆解的框架，帮我完善每个模块的细节，生成完整的PRD文档，包含： 1. 项目简介（明确项目用途） 2. 用户角色（明确角色权限） 3. 核心功能需求（每个功能写清楚操作方式） 4. 业务规则（明确约束，比如金额、日期要求） 5. 异常场景处理（操作错误时的提示） 全程只讲业务，不要技术、不要代码，尽量简洁，贴合我“简易、无复杂功能”的需求。
```

## 需求文档转换成.md

```JSON
帮我把这个项目需求文档改成 markdown 格式的形式，要求：不能修改或者删除文档中的内容，需要将内容完全进行转换,直接给出可直接复制的markdown代码
```

## Opencpce 初始化

终端输入

```JSON
openspec init
```

## 需求描述

```JSON
我现在需要做一个*****系统
请你先完全阅读，理解，并熟记我接下来发送的项目需求文档
先暂时不需要你做涉及，也不需要写代码，不需要拓展功能
只需要完整的记住所有的业务规则，功能，角色，以及限制条件
后期我会采用 Openspec+superpowers 的方式进行开发，你先明确一下需求吧

下面是完整的需求文档：
@docs/需求文档.md 
```

确认一下 ai 是否完整获取需求文档，让他复述一下需求

```JSON
请你对我刚刚提供的需求文档，做纯业务提炼梳理：
1. 用简短文字总结项目整体是做什么的
2. 拆分所有用户角色和对应权限范围
3. 罗列全部必须实现的功能清单（逐条列出）
4. 整理所有硬性业务限制、数据规则、禁止操作
5. 标出文档中模糊、有歧义、需要我确认的内容

全程只讲业务，不要任何技术、框架、代码相关内容。
```

ai 梳理完需求后，让 ai先初步给出一个最小确认清单，先第一次进行需求明确（后期还会进行多次的需求确认（openspec 的explore以及superpowers的 brainstorming，以减少 ai 对需求理解的歧义，框定边界，同时看看是否有哪些细节是我们没有想到或者注意到的）

```JSON
给我整理一版最小确认清单，我需要先进行确认，确认完之后我还会使用 superpowers 的brainstorming，进一步明确需求
```

将最小需求文档整理成 markdown 文件，并让 ai 再一次梳理业务需求

```JSON
@docs/最小需求清单.md 这个是我对于以上的模糊点与待确认项整理的确认文档，回答了以上问题，请你先阅读一下，然后梳理一下业务需求
```

## 技术探究（OpenSpec explore）

```JSON
请先进入 OpenSpec explore，不写代码。（后端优先采用 Go 语言开发，如果涉及到框架可以采用 Gin 框架，以及 GORM，数据库采用 MySQL），如果涉及到前端技术、整体开发架构以及其他技术细节，请你根据本项目实际情况，选择最适合本项目的轻量技术组合
输出：
- 前后端技术栈候选（2-3套）
- 每套方案优缺点、风险、成本
- 推荐方案与理由
- 模块边界、数据流、权限模型
- 可直接写入 proposal 的决策清单
```

## 规格正式落地（OpenSpec）

```JSON
 /opsx-propose 需要使用 openspec 去完成规格文档，请你根据以上对话，以及项目中相关的文档，帮我把需求转成变更提案与规格
```

## 需求探索与边界澄清（Superpowers）

```JSON
/brainstorming  刚刚已经初步梳理了一遍需求以及需要确认的地方，我现在需要你更细致的检查一下，对刚生成的 openspec 变更做二次澄清，先不要写代码，先系统整理我的需求、边界条件、成功标准、风险和可能遗漏项等问题
```

## 实施计划生成（Superpowers）

```JSON
/writing-plans 基于上面的 spec 产出详细计划@openspec/changes/employee-management-mvp  ，以及原来brainstorming对话产出的相关文档@docs/superpowers/specs/2026-04-23-employee-management-mvp-design.md ，你整理一下该项目的编码思路，看看你的需求是否明确，或者还有哪些地方不够明确的，请给出还需要确认的地方，如果已经明确，可以使用 superpowers 的 /writing-plans 生成实施计划，必须包含：文件路径、TDD步骤、命令、预期结果、提交节奏
```

## 选择执行模式（Superpowers）

### A. 小需求（推荐你先用）：顺序执行

```JSON
请使用 executing-plans skill，
按 implementation plan 从 Task 1 开始顺序执行。
每完成一个 task，汇报：改动文件、测试结果、下一步。
```

### B. 中大型需求：并行子代理

```JSON
请使用 subagent-driven-development skill，
按以上规定的规范和计划拆分可并行任务执行；
每轮给我并行分组、依赖关系、合并与验证结果。
```

## 实施阶段固定规则（强烈建议每次加上）

- `test-driven-development`（实现/修复时可自动按 TDD 做）
- `systematic-debugging`（遇到失败时可自动切换）

```JSON
执行规则：
所有功能和修复必须按 test-driven-development 执行
若测试失败/根因不明/回归，立即切换 systematic-debugging
不要宣称完成，直到 verification-before-completion 通过
每个 task 完成后同步更新 openspec tasks 状态
```

##  完成前验收（Superpowers）

- `verification-before-completion`（结束前可自动补验收）

```JSON
请执行 verification-before-completion。
给出真实命令、退出码、关键输出结论，并按需求清单逐条对照完成情况。
```

## 收尾代码审查（Superpowers）

- `requesting-code-review`（任务收尾时可自动发起）

```JSON
请执行 requesting-code-review，对照 OpenSpec 需求检查遗漏和风险
重点检查：需求漏项、行为回归、权限边界、测试覆盖缺口。
请执行 finishing-a-development-branch，
给出下一步建议：提交策略、是否开PR、是否需要补充验证。
```

## 回写 OpenSpec 状态

```JSON
基于当前项目的代码实际完成情况，更新@openspec/changes/employee-management-mvp 勾选状态
必要时补充 design/spec 的最终实现差异说明
```

### 全部完成后可归档

```JSON
/opsx:archive-change 执行归档
```