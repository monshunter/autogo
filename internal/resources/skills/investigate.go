package skills

import "autogo/internal/resources/model"

var investigateContent = `---
name: autogo-investigate
description: "通过复现、证据和对照实验定位问题或建立系统事实；在根因未知、代码陌生或失败重复时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "executor"
  risk-ceiling: "R3"
  group: "investigation"
  native-agent-first: "true"
---
# autogo-investigate
## 目标
在修改前建立可复核的问题模型、系统事实、根因候选和验证路径，避免凭症状或记忆直接编码。
## 触发条件
- 事实不足或代码库陌生
- Bug、测试失败、环境异常或规范—实现漂移
- 同一失败重复出现
- 需要调研但尚未决定修改

## 输入与发现
- Progress 中当前父 Plan、已领取子 Spec、Stage 和 Next Action
- 用户现象、日志、错误、相关代码和历史变更
- 规范事实与实际运行状态
- 可安全执行的只读或低副作用检查

## 输出与持久制品
- 已确认事实、假设、排除项和不确定性
- 根因或按概率排序的候选根因
- 最小复现、影响范围和建议下一步
- 需要补充的 Spec/Design/Plan 或 Human Gate
- 已回写的 Progress 调查结论、阻塞或下一 Skill

## 副作用与 Human Gate
默认只读；为复现执行的环境操作必须可逆并遵守 autogo-env-manage 约束。

## 执行步骤
1. 从 Progress 确认调查所属父 Plan 和子 Spec；无当前任务时返回 autogo-change-intake
2. 明确问题边界和成功判据
3. 建立从入口到失败点的数据流、状态和依赖图
4. 优先复现；不能复现时收集最小证据
5. 用对照实验逐个排除候选，不同时改变多个变量
6. 定位根因后评估影响、风险、修复和回归验证
7. 将事实、Evidence、Stage 和 Next Action 回写 Progress
8. 纯调研 Spec 完成验收后进入 autogo-change-close；需要变更则返回 autogo-change-intake 或对应写入 Skill

## 验证与完成
- 结论能指向代码、日志、命令或实验
- 事实与推断明确分离
- 复现或无法复现的条件被记录
- 建议修复针对根因而非仅症状
- 当前 Spec 的调查状态和 Next Action 已与 Evidence 对账

## 失败、重试与幂等
证据互相冲突时保留冲突并设计新的辨别实验；无法安全复现时提高风险而非猜测。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var investigate = model.Asset{
	ID:      "skills/autogo-investigate/SKILL.md",
	Path:    "skills/autogo-investigate/SKILL.md",
	Content: model.DecodeRawContent(investigateContent),
	Mode:    model.ModeFile,
}
