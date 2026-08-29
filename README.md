# LLM 登录与授权 Demo

Go/Gin + SQLite 后端和 Vue 3 前端的登录、会话及固定 RBAC 示例。普通注册用户为 `member`，资源 A 可访问；管理员由环境变量首次初始化，可访问资源 A/B。注册用户名通过 OpenAI 兼容接口审核。

## 本地运行

```powershell
Copy-Item .env.example .env
# 编辑根目录 .env，填写 LLM 和管理员配置

cd web
npm ci
npm run build

cd ../server
go run ./cmd/server
```

生产构建后的前端由 Go 服务托管（完整静态托管与 API 路由按部署配置启用）。复制 `.env.example` 并配置 LLM 与管理员凭据；不要提交密钥。

服务从 server 目录启动时会自动读取项目根目录的 .env；已经由系统或部署平台注入的环境变量优先，不会被 .env 覆盖。APP_ENV=production 使用真实 LLM，只有测试时才设置 APP_ENV=test 使用假审核器。

## 架构与安全

HTTP 层、账户服务、moderation 接口、SQLite repository 分离。服务端只保存 bcrypt 密码哈希和 SHA-256 会话摘要；Cookie 为 HttpOnly、SameSite=Strict，可配置 Secure。资源 B 始终由后端 admin 中间件保护，前端隐藏菜单不构成安全边界。状态变更请求校验 Origin。

## 三天计划与作业说明

第一天完成领域模型、SQLite、密码/会话和 API；第二天完成 LLM 兼容客户端、Vue 页面、路由守卫与测试；第三天完成容器、CI、文档和真实 HTTP 验收。

整体技术栈为 Go/Gin、SQLite、Vue/Vite。设计出发点是用最小单体展示认证与 RBAC，并保留 moderation provider 替换边界。AI coding 主要用于脚手架、测试样例和文档整理；token 仅按对话输入输出粗略估算，不宣称平台精确计费，最大投入环节是跨层接口联调。开发者本人耗时最多的是 Windows 环境依赖、SQLite/会话边界和 HTTP 验收。最高优先级是后端权限与 fail-closed，因为 UI 不能替代授权。

## 部署与持久化

`docker build -t llm-auth-demo .` 后运行时将 `/app/data` 挂载为持久卷，并通过环境变量注入管理员和 LLM 配置。首次启动初始化管理员，之后不会覆盖已有账号。部署后依次验证匿名 A/B、member A/B、admin A/B、退出和过期会话。

## CI/CD 自动部署

推送到 `main` 的提交会依次触发两个流水线（方式与 gin 博客项目一致）：

1. **CI**（`.github/workflows/ci.yml`）：Go 后端 gofmt/vet/build/race 测试并上传覆盖率；Vue 前端构建与测试；部署脚本与生产 Compose 校验；两个生产镜像的 Buildx 构建校验（不推送）。
2. **Release and Deploy**（`.github/workflows/release-deploy.yml`）：CI 通过后构建并推送 `ghcr.io/fcy222fcy/llm-auth-demo-backend` 与 `llm-auth-demo-nginx`（tag 为 `sha-<commit>` 与 `latest`），随后 SSH 到生产服务器执行 `deploy/deploy.sh`（拉取镜像 → 启动 → 健康检查 → 失败自动回滚到上一版本）。

### 生产服务器准备

- 部署目录（`DEPLOY_PATH`）下的 `docker-compose.prod.yml` 与 `deploy.sh` 由流水线自动同步；
- `deploy/.env`：从根目录 `.env.example` 复制并填写 `LLM_BASE_URL`、`LLM_API_KEY`、`LLM_MODEL`、`ADMIN_USERNAME`、`ADMIN_PASSWORD`；HTTPS 下建议 `COOKIE_SECURE=true`；
- `deploy/ssl/`：放入 `fullchain.pem` 与 `privkey.pem`（如 certbot 签发），nginx 网关以 HTTPS 提供 `login.fcyan.xyz`；
- 域名 `login.fcyan.xyz` 的 A 记录指向服务器，网关默认映射 80/443（`GATEWAY_PORT` 可调）。

### GitHub Actions 配置

仓库 Settings → Secrets and variables → Actions 中需配置：

| 类型 | 名称 | 说明 |
| --- | --- | --- |
| Secret | `SSH_HOST` / `SSH_PORT` / `SSH_USER` | 服务器 SSH 连接信息 |
| Secret | `SSH_PRIVATE_KEY` / `SSH_KNOWN_HOSTS` | 部署用 ed25519 私钥与 `known_hosts` |
| Secret | `GHCR_USERNAME` / `GHCR_TOKEN` | 服务器登录 GHCR 的账号与 PAT（`read:packages`） |
| Variable | `DEPLOY_PATH` | 服务器部署目录，如 `/opt/llm-auth-demo` |

## 验证边界

`APP_ENV=test` 下使用 fake moderation 验证流程；未提供真实 LLM 配置前，不宣称具体供应商运行时已验证。详见 `docs/llm-moderation.md`。
