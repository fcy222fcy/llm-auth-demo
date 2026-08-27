# LLM Auth Demo Implementation Plan

## Execution status (2026-08-27)

- [x] Local scaffold, Git main branch, Go health slice
- [x] Configuration, SQLite schema, users, password and sessions
- [x] Fake/OpenAI-compatible moderation client and tests
- [x] Account registration/login, admin seed, HTTP authorization and Cookie tests
- [x] Vue login/register/resource/403 shell, router guard, API/session tests
- [x] Dockerfile, CI, README and moderation notes
- [x] Go tests, vet, frontend tests/build, diff and secret scan
- [ ] Docker image build — blocked: Docker Desktop Linux daemon pipe unavailable
- [ ] Go race test — blocked: local CGO compiler gcc unavailable
- [ ] Browser/375px visual acceptance — handoff to root conversation
- [ ] Real LLM smoke test — blocked: no real provider credentials supplied
- [ ] GitHub remote creation/push — blocked: connector has no create-repository tool and gh is unavailable

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 在 `E:\goCode\llm-auth-demo` 建成一个 Go + Vue 3 的登录/授权 Demo，普通注册用户只能访问资源 A，环境变量初始化的管理员可以访问 A/B，注册用户名必须经过 OpenAI 兼容 LLM 审核。

**Architecture:** 单仓库、单服务部署。Vue 生产文件由 Go 服务托管；Go 按配置、领域、SQLite、认证、用户名审核、HTTP API 分包。认证采用数据库支持的随机会话 Cookie，授权在后端中间件强制执行。

**Tech Stack:** Go 1.24、Gin、modernc SQLite、bcrypt、Vue 3、Vite、Vue Router、Vitest、Docker、GitHub Actions。

**Spec:** `docs/superpowers/specs/2026-08-27-llm-auth-demo-design.md`（源文件位于任务工作区 `outputs/2026-08-27-llm-auth-demo-design.md`）

## Global Constraints

- 项目根目录固定为 `E:\goCode\llm-auth-demo`，创建前确认目标不存在或为空；不得覆盖 `E:\goCode` 下其他项目。
- 不读取、打印、提交任何真实 API Key、管理员密码、Cookie 或完整会话令牌。
- Git 提交中只包含本项目文件；每个任务通过测试后单独提交。
- 普通注册永远产生 `member`，客户端请求体没有角色字段。
- LLM 失败、超时、限流或响应不可解析时拒绝本次注册并返回 503。
- SQLite 文件路径、Cookie Secure、会话时长、LLM 配置和管理员初始化值全部来自环境变量。
- 使用 npm，不使用 pnpm；本机 pnpm 已确认会因 `lstat C:\Users\fcy` 返回 EPERM。
- 若 Go 默认缓存出现 Access denied，改用项目内 `.cache\go-build` 和 `.cache\go-mod`，不得修改系统级缓存权限。
- 未获得真实 LLM 配置前，只能声称“代码已接入、假服务已验证”，不能声称供应商运行时已验证。
- GitHub 远程仓库创建是最后一步；当前连接器不能新建仓库且本机没有 `gh`，不得伪称远程仓库已创建。

## Planned File Map

```text
llm-auth-demo/
├─ .github/workflows/ci.yml             # Go、前端和生产构建 CI
├─ docs/
│  ├─ superpowers/specs/2026-08-27-llm-auth-demo-design.md
│  ├─ superpowers/plans/2026-08-27-llm-auth-demo.md
│  └─ llm-moderation.md                 # 提示词迭代和真实验证边界
├─ server/
│  ├─ cmd/server/main.go                # 装配依赖与启动服务
│  ├─ internal/config/config.go         # 环境变量解析与校验
│  ├─ internal/domain/user.go           # User、Role
│  ├─ internal/store/sqlite.go           # 建库和迁移
│  ├─ internal/store/users.go            # 用户持久化
│  ├─ internal/store/sessions.go         # 会话持久化
│  ├─ internal/auth/password.go          # bcrypt
│  ├─ internal/auth/session.go           # token 生成和摘要
│  ├─ internal/moderation/moderator.go   # 接口、Decision、错误
│  ├─ internal/moderation/openai.go      # OpenAI 兼容客户端
│  ├─ internal/account/service.go        # 注册、登录、身份恢复、退出
│  ├─ internal/httpapi/errors.go         # 稳定错误协议
│  ├─ internal/httpapi/handlers.go       # auth/resource handlers
│  ├─ internal/httpapi/middleware.go     # 认证和角色校验
│  ├─ internal/httpapi/router.go         # 路由和 SPA 托管
│  └─ internal/testutil/testdb.go        # 临时 SQLite 测试辅助
├─ web/
│  ├─ src/api/client.ts                  # fetch 与 ApiError
│  ├─ src/auth/session.ts                # 当前用户状态
│  ├─ src/router/index.ts                # 路由守卫
│  ├─ src/views/{Login,Register,ResourceA,ResourceB,Forbidden}.vue
│  ├─ src/components/AppShell.vue
│  ├─ src/styles.css
│  └─ src/**/*.test.ts                   # Vitest 测试
├─ .env.example
├─ .gitignore
├─ Dockerfile
├─ LICENSE
└─ README.md
```

---

### Task 1: Safe scaffold, local Git repository, and health slice

**Files:**
- Create: all root scaffold files, `server/go.mod`, `server/cmd/server/main.go`, `server/internal/httpapi/router.go`, `server/internal/httpapi/router_test.go`
- Create: `web/package.json`, Vite/TypeScript config, `web/src/main.ts`, `web/src/App.vue`
- Copy: approved spec and this plan into the paths listed above

**Interfaces:**
- Produces: `httpapi.NewRouter(Dependencies) http.Handler`; initially `Dependencies` may be empty and grows in later tasks.
- Produces: `GET /api/health -> 200 {"status":"ok"}`.

- [ ] **Step 1: Validate the target and create only the intended directory**

In PowerShell, resolve `E:\goCode`, verify it exists, verify `E:\goCode\llm-auth-demo` is absent or empty, then create that exact directory. Stop and report if it contains files. Initialize `git` with branch `main`.

- [ ] **Step 2: Copy the approved spec and plan**

Copy the two files from the task workspace `outputs` directory into `docs/superpowers/specs/2026-08-27-llm-auth-demo-design.md` and `docs/superpowers/plans/2026-08-27-llm-auth-demo.md`. Do not edit away the runtime-verification boundaries.

- [ ] **Step 3: Write the failing health test**

```go
func TestHealth(t *testing.T) {
    req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
    rec := httptest.NewRecorder()
    NewRouter(Dependencies{}).ServeHTTP(rec, req)
    if rec.Code != http.StatusOK || rec.Body.String() != "{\"status\":\"ok\"}" {
        t.Fatalf("unexpected response: %d %s", rec.Code, rec.Body.String())
    }
}
```

- [ ] **Step 4: Run the focused test and confirm RED**

Run from `server`: `go test ./internal/httpapi -run TestHealth -count=1`. Expected: compile failure because `NewRouter` is not defined.

- [ ] **Step 5: Implement the minimal Gin router and process entrypoint**

`NewRouter` must use `gin.New()`, recovery middleware, JSON health response, and no global mutable Gin state. `main.go` starts the returned handler using `http.Server` and later accepts dependencies without changing the router signature.

- [ ] **Step 6: Add the Vue shell**

Use Vue 3 + Vite + TypeScript. The first screen must render the title `LLM 登录与授权 Demo`; do not add authentication behavior yet.

- [ ] **Step 7: Verify baseline**

Run `go test ./... -count=1`, `npm.cmd install`, `npm.cmd run build`, and `git diff --check`. Expected: all succeed.

- [ ] **Step 8: Commit**

```text
chore: scaffold llm auth demo
```

---

### Task 2: Configuration, SQLite migration, and users

**Files:**
- Create: `server/internal/config/config.go`, `config_test.go`
- Create: `server/internal/domain/user.go`
- Create: `server/internal/store/sqlite.go`, `users.go`, `users_test.go`
- Create: `server/internal/testutil/testdb.go`

**Interfaces:**
- Produces: `config.Load() (Config, error)` where `Config` contains `Addr`, `DatabasePath`, `WebDistDir`, `CookieSecure`, `SessionTTL`, `LLMBaseURL`, `LLMAPIKey`, `LLMModel`, `LLMTimeout`, `AdminUsername`, `AdminPassword`.
- Produces: `domain.RoleMember`, `domain.RoleAdmin`, and `domain.User{ID, Username, PasswordHash, Role, CreatedAt}`.
- Produces: `store.UserRepository` with `Create(ctx, username, passwordHash string, role domain.Role) (domain.User, error)`, `ByUsername(ctx, username string) (domain.User, error)`, `ByID(ctx, id int64) (domain.User, error)`.
- Produces: sentinel `store.ErrNotFound`, `store.ErrUsernameExists`.

- [ ] **Step 1: Write config tests**

Cover defaults (`:8080`, `./data/app.db`, `24h`, `8s`) and rejection of missing LLM fields outside explicit test mode, session TTL below 5 minutes, and an admin username without an admin password.

- [ ] **Step 2: Run config tests and confirm RED**

Run `go test ./internal/config -count=1`. Expected: compile failure for missing `Load`.

- [ ] **Step 3: Implement typed config parsing**

Parse only documented environment names. Return errors that name the invalid variable but never echo its secret value. `APP_ENV=test` may use fake moderation without LLM credentials; other environments require all three LLM variables.

- [ ] **Step 4: Write repository tests before schema code**

Tests must prove creation returns `member`, lookup by normalized exact username works, duplicate username maps to `ErrUsernameExists`, and a missing user maps to `ErrNotFound`.

- [ ] **Step 5: Run repository tests and confirm RED**

Run `go test ./internal/store -run User -count=1`. Expected: compile failure for missing repository.

- [ ] **Step 6: Implement migration and repository**

Use `database/sql` with `modernc.org/sqlite`. Create `users` with unique `username`, checked `role IN ('member','admin')`, and UTC timestamp. Enable foreign keys and a busy timeout on every connection configuration.

- [ ] **Step 7: Verify and commit**

Run `go test ./internal/config ./internal/store -count=1`, `go test ./... -count=1`, and `git diff --check`.

```text
feat: add configuration and user storage
```

---

### Task 3: Passwords, server-side sessions, and admin seeding

**Files:**
- Create: `server/internal/auth/password.go`, `password_test.go`, `session.go`, `session_test.go`
- Create: `server/internal/store/sessions.go`, `sessions_test.go`
- Modify: `server/internal/store/sqlite.go`
- Create: `server/internal/account/admin.go`, `admin_test.go`

**Interfaces:**
- Produces: `auth.HashPassword(password string) (string, error)` using bcrypt cost 12 and `auth.CheckPassword(hash, password string) bool`.
- Produces: `auth.NewSessionToken() (raw string, digest string, error)` and `auth.DigestSessionToken(raw string) string` using 32 random bytes and SHA-256 hex digest.
- Produces: `store.SessionRepository.Create(ctx, digest string, userID int64, expiresAt time.Time) error`, `UserByDigest(ctx, digest string, now time.Time) (domain.User, error)`, `Delete(ctx, digest string) error`.
- Produces: `account.EnsureAdmin(ctx, users, username, password string) error`; empty username/password means no seed, an existing non-admin with the same name returns an error.

- [ ] **Step 1: Write password and token tests**

Assert hashes differ from plaintext, correct password passes, wrong password fails, two tokens differ, raw token is not equal to digest, and digest is deterministic.

- [ ] **Step 2: Confirm RED**

Run `go test ./internal/auth -count=1`. Expected: compile failure.

- [ ] **Step 3: Implement password and token helpers**

Reject passwords shorter than 10 or longer than 128 bytes before bcrypt. Never return the raw token in an error.

- [ ] **Step 4: Write session repository tests**

Test valid lookup, expired lookup returns `ErrNotFound`, deletion invalidates the session, and only a digest—not raw token—is persisted.

- [ ] **Step 5: Implement sessions and admin seed**

Migration creates `sessions(token_hash PRIMARY KEY, user_id, expires_at, created_at)` with cascading user foreign key. Admin seed hashes the configured password and creates role `admin` only when no user has that username.

- [ ] **Step 6: Verify and commit**

Run `go test ./internal/auth ./internal/store ./internal/account -count=1`, then `go test ./... -count=1`.

```text
feat: add secure sessions and admin seed
```

---

### Task 4: OpenAI-compatible username moderation

**Files:**
- Create: `server/internal/moderation/moderator.go`, `openai.go`, `openai_test.go`
- Create: `server/internal/moderation/policy.go`, `policy_test.go`
- Create: `docs/llm-moderation.md` initial policy section

**Interfaces:**
- Produces: `moderation.Decision{Allowed bool, Category string, Reason string}`.
- Produces: `moderation.Moderator` with `ModerateUsername(ctx context.Context, username string) (Decision, error)`.
- Produces: `moderation.ErrUnavailable`, `moderation.ErrInvalidResponse`.
- Produces: `moderation.NewOpenAIClient(baseURL, apiKey, model string, timeout time.Duration) Moderator`.
- Produces: `moderation.ValidateUsernameFormat(username string) error` for 3–20 Unicode characters, allowing letters, digits, `_`, `-`, rejecting controls and pure punctuation.

- [ ] **Step 1: Write table-driven local policy tests**

Include Chinese, English, digits, underscore and hyphen as valid shapes; include 2 chars, 21 chars, control characters, whitespace-only and punctuation-only as invalid shapes.

- [ ] **Step 2: Write fake-provider HTTP tests**

Use `httptest.Server` to verify request authorization, configured model, password absence, username placement as data, accepted JSON, denied JSON, non-2xx mapping to `ErrUnavailable`, timeout mapping to `ErrUnavailable`, malformed JSON and unknown category mapping to `ErrInvalidResponse`.

- [ ] **Step 3: Confirm RED**

Run `go test ./internal/moderation -count=1`. Expected: compile failure.

- [ ] **Step 4: Implement strict moderation client**

Call `/chat/completions` relative to the configured base URL. Use a versioned system prompt (`username-policy-v1`), temperature 0, and request a JSON object when the provider supports the compatible field. Accept only categories `none`, `hate`, `sexual`, `violence`, `illegal`, `impersonation`, `harassment`, `spam`; require `allowed=true` only with `category=none`.

- [ ] **Step 5: Document the initial evaluation set**

Record representative allowed and rejected usernames, expected categories, prompt-injection-shaped samples, and the fact that results are expectations against the fake provider until a real key is supplied. Do not publish offensive examples more explicitly than needed.

- [ ] **Step 6: Verify and commit**

Run `go test ./internal/moderation -count=1`, `go test ./... -count=1`, and `git diff --check`.

```text
feat: add llm username moderation
```

---

### Task 5: Account service orchestration

**Files:**
- Create: `server/internal/account/service.go`, `service_test.go`, `errors.go`

**Interfaces:**
- Consumes: user/session repositories, password helpers, `moderation.Moderator`, clock function, session TTL.
- Produces: `account.Service.Register(ctx, username, password string) (domain.User, error)`.
- Produces: `account.Service.Login(ctx, username, password string) (rawToken string, user domain.User, error)`.
- Produces: `account.Service.Authenticate(ctx, rawToken string) (domain.User, error)` and `Logout(ctx, rawToken string) error`.
- Produces errors: `ErrInvalidInput`, `ErrUsernameExists`, `ErrUsernameRejected`, `ErrModerationUnavailable`, `ErrInvalidCredentials`, `ErrUnauthenticated`.

- [ ] **Step 1: Write registration tests with a fake Moderator**

Prove format rejection skips the model; duplicate username is 409-equivalent; model denial creates no user; model error creates no user; model allow creates a bcrypt-hashed `member`; no service method accepts a role argument.

- [ ] **Step 2: Write login/session tests**

Prove correct credentials create a session, wrong username and wrong password both return the same `ErrInvalidCredentials`, authentication loads a user, expiry fails, and logout removes the server session.

- [ ] **Step 3: Confirm RED**

Run `go test ./internal/account -run 'Register|Login|Authenticate|Logout' -count=1`. Expected: compile failure.

- [ ] **Step 4: Implement the smallest orchestration**

Normalize only surrounding whitespace; preserve case so uniqueness semantics remain explicit. Execute local validation, duplicate check, moderation, hash, create in that order. Map moderation parse/provider failures to `ErrModerationUnavailable`.

- [ ] **Step 5: Verify and commit**

Run `go test ./internal/account -count=1`, `go test ./... -count=1`, and `git diff --check`.

```text
feat: implement registration and login services
```

---

### Task 6: HTTP API, cookie security, and authorization matrix

**Files:**
- Create: `server/internal/httpapi/errors.go`, `handlers.go`, `middleware.go`
- Modify: `server/internal/httpapi/router.go`, `router_test.go`
- Create: `server/internal/httpapi/auth_integration_test.go`
- Modify: `server/cmd/server/main.go`

**Interfaces:**
- Produces endpoints: `POST /api/auth/register`, `POST /api/auth/login`, `POST /api/auth/logout`, `GET /api/auth/me`, `GET /api/resources/a`, `GET /api/resources/b`.
- Cookie name: `llm_auth_session`; Path `/`; HttpOnly; SameSite Strict; Secure from config; MaxAge from session TTL.
- Produces JSON error shape: `{"error":{"code":"stable_code","message":"safe message"}}`.

- [ ] **Step 1: Write end-to-end HTTP tests**

Use a temporary SQLite database and fake Moderator. Cover status codes 400/401/403/409/422/503. Execute the full matrix: anonymous A/B -> 401; member A -> 200; member B -> 403; admin A/B -> 200. Confirm a request body containing `"role":"admin"` cannot create an admin.

- [ ] **Step 2: Write cookie and CSRF tests**

Assert HttpOnly, SameSite Strict, configured Secure, no token in JSON, logout clears the Cookie, and unsafe requests with a mismatched `Origin` are rejected. Allow missing Origin for non-browser test clients only when `APP_ENV=test`.

- [ ] **Step 3: Confirm RED**

Run `go test ./internal/httpapi -run 'Auth|Resource|Cookie|Origin' -count=1`. Expected: failing routes/statuses.

- [ ] **Step 4: Implement handlers and middleware**

Use a typed request struct that contains only username/password. Authentication middleware stores a `domain.User` in Gin context. `RequireRole(domain.RoleAdmin)` must run server-side on resource B. Return generic login errors and neutral moderation messages.

- [ ] **Step 5: Wire production dependencies**

`main.go` loads config, opens/migrates SQLite, seeds admin, builds the real LLM client, constructs account service/router, and shuts down the HTTP server on SIGINT/SIGTERM with a bounded context.

- [ ] **Step 6: Verify and commit**

Run `go test ./internal/httpapi -count=1`, `go test ./... -race -count=1`, and `go vet ./...`.

```text
feat: expose authenticated resource api
```

---

### Task 7: Vue experience and frontend tests

**Files:**
- Create/modify: all `web/src` files listed in Planned File Map
- Modify: `web/package.json`, `web/vite.config.ts`

**Interfaces:**
- Consumes the exact API endpoints and error shape from Task 6.
- Produces routes `/login`, `/register`, `/resource-a`, `/resource-b`, `/forbidden`.
- Produces `authSession.load()`, `authSession.login()`, `authSession.logout()`, `authSession.user`.

- [ ] **Step 1: Add Vitest configuration and failing API/session tests**

Mock `fetch` to prove credentials use `credentials: 'include'`, non-2xx responses throw `ApiError(code, message, status)`, and `GET /api/auth/me` restores member/admin state.

- [ ] **Step 2: Add failing router and view tests**

Test anonymous redirects to login, member navigation to B redirects to forbidden, admin may enter B, member shell hides B navigation, and registration renders distinct messages for `username_rejected` and `moderation_unavailable`.

- [ ] **Step 3: Confirm RED**

Run `npm.cmd test -- --run`. Expected: failing imports/components.

- [ ] **Step 4: Implement API client, auth state, routes and views**

Use no heavy UI framework. Provide accessible labels, keyboard-visible focus, loading/disabled states, 375px responsive layout, and clear A/B role descriptions. Do not rely on hidden navigation for security.

- [ ] **Step 5: Verify frontend**

Run `npm.cmd test -- --run`, `npm.cmd run build`, and check that build output contains no API key or admin password strings.

- [ ] **Step 6: Commit**

```text
feat: add login registration and resource pages
```

---

### Task 8: Single-container delivery, CI, and complete documentation

**Files:**
- Create: `Dockerfile`, `.dockerignore`, `.github/workflows/ci.yml`, `.env.example`, `LICENSE`
- Modify: `server/internal/httpapi/router.go`, `router_test.go`, `README.md`, `docs/llm-moderation.md`

**Interfaces:**
- Produces: `WEB_DIST_DIR` SPA serving with API routes taking precedence and index fallback only for browser routes.
- Produces: final container listening on `PORT`, storing SQLite at configurable `DATABASE_PATH`.

- [ ] **Step 1: Write SPA/static tests first**

With a temporary dist directory, assert `/` and `/resource-a` serve `index.html`, a real asset is served with its content type, `/api/unknown` remains JSON 404, and missing dist produces a clear startup/config error rather than hiding API failures.

- [ ] **Step 2: Implement static serving and multi-stage Dockerfile**

Node stage runs `npm ci` and `npm run build`; Go stage runs module download/tests/build; final non-root image contains the binary plus `web/dist`. Create the data directory and document that production must mount it persistently.

- [ ] **Step 3: Add CI**

CI runs on push and pull request: `go test ./... -count=1`, `go vet ./...`, `npm ci`, `npm test -- --run`, `npm run build`, and a production Go build with the expected `WEB_DIST_DIR` arrangement.

- [ ] **Step 4: Complete README**

Include prerequisites, local dev, production build, Docker, every environment variable, admin initialization, SQLite persistence, API/permission matrix, troubleshooting, tests, and deployment checklist. Include the assignment answers: three-day schedule, architecture/stack/design origin, actual AI Coding tools, approximate token range with estimation caveat, highest-token area, highest personal-time area excluding model time, and highest-priority security element.

- [ ] **Step 5: Complete moderation notes**

Record prompt version, cases, expected versus observed results, changes made, fail-closed rationale, and an explicit unchecked box for real-provider validation until credentials are supplied.

- [ ] **Step 6: Verify and commit**

Run all Go tests/vet, frontend tests/build, `docker build -t llm-auth-demo:local .`, `git diff --check`, and a secret-pattern scan covering common API key prefixes and configured secret variable values without printing the values.

```text
docs: add deployment and evaluation guide
```

---

### Task 9: Runtime acceptance, repository audit, and remote handoff

**Files:**
- Modify only files needed to fix acceptance failures; update `README.md` and `docs/llm-moderation.md` with verified evidence.

**Interfaces:**
- Produces a clean local `main` branch with meaningful commits and no uncommitted generated database, `.env`, caches, `node_modules`, or `dist` artifacts.

- [ ] **Step 1: Run the built application with a fake OpenAI-compatible HTTP server**

Use non-secret local environment values and a temporary SQLite path. Verify with real HTTP requests: registration allowed/rejected/unavailable, login, member A=200, member B=403, admin A=200, admin B=200, logout then A=401.

- [ ] **Step 2: Perform browser acceptance**

Open the production build locally and verify registration/login, role-based navigation, resource pages, error states and 375px viewport. Capture a screenshot only as local evidence; do not commit secrets or runtime data.

- [ ] **Step 3: Run the final verification suite from a clean state**

Run `go test ./... -race -count=1`, `go vet ./...`, `npm.cmd test -- --run`, `npm.cmd run build`, `docker build -t llm-auth-demo:local .`, `git diff --check`, and `git status --short`. Record exact pass/fail output in the handoff.

- [ ] **Step 4: Audit Git history and sensitive files**

Check branch `main`, inspect every commit summary, ensure `.env`, SQLite files, logs, caches, `node_modules`, front-end dist, API keys and admin passwords are not tracked. Create a final fix commit only if the audit changes repository files.

- [ ] **Step 5: Handle GitHub remote truthfully**

First check whether a repository-creation capability or authenticated `gh` has become available. If available, create public `llm-auth-demo`, add `origin`, push `main`, and verify the remote HEAD. If unavailable, stop only this remote step and report: local repository path, branch, commits, exact missing capability, and the single user action needed (create an empty public repo and provide its URL). Do not invent a URL or claim a push.

- [ ] **Step 6: Real-provider smoke test when configuration is supplied**

If the user has supplied Base URL, model and key through environment variables, run allowed/rejected test usernames without printing secrets and update the moderation document with provider/model, date, cases and observations. If not supplied, leave the document explicitly marked “not runtime verified”.

- [ ] **Step 7: Final handoff to the root conversation**

Report commit hashes, verification commands and outcomes, local runtime URL used, fake-versus-real LLM evidence boundary, GitHub remote state, remaining blockers, and any deviations from this plan.

## Root Conversation Acceptance Checklist

The root conversation must independently verify before declaring completion:

- [ ] `E:\goCode\llm-auth-demo` is the exact target and unrelated projects are untouched.
- [ ] Design and plan are present in the repository.
- [ ] Registration cannot accept a client-selected role.
- [ ] LLM provider/parse failures fail closed.
- [ ] Passwords and sessions are stored only as hashes/digests.
- [ ] Permission matrix is enforced by backend HTTP tests and real HTTP requests.
- [ ] Frontend guards are UX only; direct resource B API access as member returns 403.
- [ ] Go tests/race/vet, frontend tests/build, Docker build and diff checks pass with fresh output.
- [ ] No secrets or runtime data are tracked.
- [ ] README answers every requested Markdown question without invented precision.
- [ ] GitHub remote/push status is verified from actual tools, or the external creation blocker is stated precisely.
