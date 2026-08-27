# LLM 登录与授权 Demo

Go/Gin + SQLite 后端和 Vue 3 前端的登录、会话及固定 RBAC 示例。普通注册用户为 `member`，资源 A 可访问；管理员由环境变量首次初始化，可访问资源 A/B。注册用户名通过 OpenAI 兼容接口审核。

## 本地运行

```powershell
cd web; npm install; npm run build
cd ../server; go mod tidy; go run ./cmd/server
```

生产构建后的前端由 Go 服务托管（完整静态托管与 API 路由按部署配置启用）。复制 `.env.example` 并配置 LLM 与管理员凭据；不要提交密钥。

## 架构与安全

HTTP 层、账户服务、moderation 接口、SQLite repository 分离。服务端只保存 bcrypt 密码哈希和 SHA-256 会话摘要；Cookie 为 HttpOnly、SameSite=Strict，可配置 Secure。资源 B 始终由后端 admin 中间件保护，前端隐藏菜单不构成安全边界。状态变更请求校验 Origin。

## 三天计划与作业说明

第一天完成领域模型、SQLite、密码/会话和 API；第二天完成 LLM 兼容客户端、Vue 页面、路由守卫与测试；第三天完成容器、CI、文档和真实 HTTP 验收。

整体技术栈为 Go/Gin、SQLite、Vue/Vite。设计出发点是用最小单体展示认证与 RBAC，并保留 moderation provider 替换边界。AI coding 主要用于脚手架、测试样例和文档整理；token 仅按对话输入输出粗略估算，不宣称平台精确计费，最大投入环节是跨层接口联调。开发者本人耗时最多的是 Windows 环境依赖、SQLite/会话边界和 HTTP 验收。最高优先级是后端权限与 fail-closed，因为 UI 不能替代授权。

## 部署与持久化

`docker build -t llm-auth-demo .` 后运行时将 `/app/data` 挂载为持久卷，并通过环境变量注入管理员和 LLM 配置。首次启动初始化管理员，之后不会覆盖已有账号。部署后依次验证匿名 A/B、member A/B、admin A/B、退出和过期会话。

## 验证边界

`APP_ENV=test` 下使用 fake moderation 验证流程；未提供真实 LLM 配置前，不宣称具体供应商运行时已验证。详见 `docs/llm-moderation.md`。
