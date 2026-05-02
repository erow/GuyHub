# GuyHub
面向开发者的开源代码托管平台，提供Git仓库管理、协作开发、CI/CD流水线、Issue跟踪、Pull Request评审等核心功能。

## 项目结构
- `src/`：核心源代码目录，前后端代码按模块拆分
- `tests/`：单元测试、集成测试、E2E测试代码
- `docs/`：项目需求说明书、API文档、架构设计文档、开发规范
- `reports/`：开发进度报告、测试报告、性能分析报告
- `assets/`：静态资源、UI设计稿、Logo素材

## 技术栈（待最终确认）
- 后端：Golang + Gin + PostgreSQL + Redis
- 前端：React 18 + TypeScript + Tailwind CSS
- 基础设施：Docker + Kubernetes + CI/CD (GitHub Actions)

## 开发规范
1. 每3小时自动推进开发，由总协调人Agent调度编程Agent和测试Agent完成任务
2. 所有代码提交需附带单元测试，测试覆盖率不低于80%
3. 功能开发完成后需提交测试报告，确认无阻塞问题后方可进入下一阶段

