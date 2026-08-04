package skills

import "autogo/internal/resources/model"

var envManageContent = `---
name: autogo-env-manage
description: "发现并安全管理项目测试与运行环境；在 Docker、Kubernetes、数据库或外部依赖需要操作时使用。"
metadata:
  harness-version: "{{AUTOGO_VERSION}}"
  harness-type: "executor"
  risk-ceiling: "R3"
  group: "operations"
  native-agent-first: "true"
---
# autogo-env-manage
## 目标
发现并安全管理项目运行、测试和依赖环境，保持状态透明、操作可逆和清理可控。
## 触发条件
- 实现、调查、E2E 或部署需要启动/停止依赖
- Docker、K8s、数据库、Redis 等环境异常

## 输入与发现
- 项目真实 README/Makefile/Taskfile/compose/manifests/scripts
- Progress 中当前父 Plan、子 Spec、调用方 Plan Item 和 Next Action
- 目标环境、当前状态、数据保留和风险要求

## 输出与持久制品
- 环境状态、执行动作和结果
- 端口、版本、依赖健康与异常
- 清理/恢复记录和下一步
- 已回写的 Progress 环境 Evidence、阻塞或 Next Action

## 副作用与 Human Gate
可能产生环境副作用；reset/delete/drop/prune、共享/生产环境均受 R3 门禁。

## 执行步骤
1. 从 Progress 确认当前子 Spec 和调用环境操作的 Plan Item
2. 先发现项目真实入口，不凭经验猜命令
3. 区分 inspect/status/prepare/start/stop/restart 与 reset/delete/prune
4. 变更前记录当前状态和影响范围
5. 优先使用项目已有脚本和隔离环境
6. 每个动作后执行健康检查并回写 Progress Evidence/Next Action
7. 破坏性动作单独升级风险并请求必要确认，将等待状态写入 Progress

## 验证与完成
- 目标服务健康且版本/配置正确
- 未误伤其他项目或共享环境
- 临时资源按约定清理或明确保留
- 环境结果与当前 Spec/Plan Item 的 Progress 状态一致

## 失败、重试与幂等
状态不明时停止破坏性操作；相同启动失败转 autogo-investigate。
- 重复执行前读取当前文件、Git 和运行状态；不重复创建已存在制品或重复执行已生效副作用。
- 相同失败再次出现时停止机械重试，回到 \u0060autogo-investigate\u0060 或上层设计。
- 状态和文档由 Agent 自动维护，不要求用户执行 Harness CRUD 命令。
`

var envManage = model.Asset{
	ID:      "skills/autogo-env-manage/SKILL.md",
	Path:    "skills/autogo-env-manage/SKILL.md",
	Content: model.DecodeRawContent(envManageContent),
	Mode:    model.ModeFile,
}
