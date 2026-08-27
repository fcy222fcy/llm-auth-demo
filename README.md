# LLM 登录与授权 Demo

Go/Gin + SQLite 后端和 Vue 3 前端的登录、会话及固定 RBAC 示例。普通注册用户为 `member`，资源 A 可访问；管理员由环境变量首次初始化，可访问资源 A/B。注册用户名通过 OpenAI 兼容接口审核。

## 本地运行

```powershell
cd server; go mod tidy; go run ./cmd/server
cd web; npm install; npm run build
```

生产构建后的前端由 Go 服务托管（完整静态托管与 API 路由按部署配置启用）。复制 `.env.example` 并配置 LLM 与管理员凭据；不要提交密钥。

## 验证边界

`APP_ENV=test` 下使用 fake moderation 验证流程；未提供真实 LLM 配置前，不宣称具体供应商运行时已验证。详见 `docs/llm-moderation.md`。
