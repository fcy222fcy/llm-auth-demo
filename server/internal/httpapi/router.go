package httpapi

import (
	"errors"
	"github.com/gin-gonic/gin"
	"llm-auth-demo/server/internal/account"
	"llm-auth-demo/server/internal/auth"
	"llm-auth-demo/server/internal/domain"
	"llm-auth-demo/server/internal/moderation"
	"llm-auth-demo/server/internal/store"
	"net/http"
	"os"
	"time"
)

type Dependencies struct {
	Accounts     account.Service
	CookieSecure bool
	WebDistDir   string
	AppEnv       string
	SessionTTL   time.Duration
}

func NewRouter(d Dependencies) http.Handler {
	r := gin.New()
	r.Use(gin.Recovery())
	r.Use(func(c *gin.Context) { c.Set("app_env", d.AppEnv); c.Next() })
	r.GET("/api/health", func(c *gin.Context) { c.JSON(200, gin.H{"status": "ok"}) })
	r.POST("/api/auth/register", func(c *gin.Context) {
		if !sameOrigin(c) {
			errResp(c, 403, "csrf_origin", "请求来源不合法")
			return
		}
		var in struct{ Username, Password string }
		if c.BindJSON(&in) != nil {
			errResp(c, 400, "invalid_request", "请求格式错误")
			return
		}
		u, e := d.Accounts.Register(c, in.Username, in.Password)
		if e != nil {
			code := 503
			if errors.Is(e, account.ErrInvalidInput) {
				code = 400
			}
			if e == store.ErrUsernameExists {
				code = 409
			}
			if e == moderation.ErrRejected {
				code = 422
			}
			msg := "registration unavailable"
			if code == 409 {
				msg = "username already exists"
			}
			if code == 422 {
				msg = "username rejected by community policy"
			}
			if code == 400 {
				errResp(c, 400, "invalid_input", "请求字段不合法")
			} else if code == 409 {
				errResp(c, 409, "username_exists", msg)
			} else if code == 422 {
				errResp(c, 422, "moderation_rejected", msg)
			} else {
				errResp(c, 503, "moderation_unavailable", msg)
			}
			return
		}
		c.JSON(201, gin.H{"id": u.ID, "username": u.Username, "role": u.Role})
	})
	r.POST("/api/auth/login", func(c *gin.Context) {
		if !sameOrigin(c) {
			errResp(c, 403, "csrf_origin", "请求来源不合法")
			return
		}
		var in struct{ Username, Password string }
		if c.BindJSON(&in) != nil {
			errResp(c, 400, "invalid_request", "请求格式错误")
			return
		}
		tok, u, e := d.Accounts.Login(c, in.Username, in.Password)
		if e != nil {
			errResp(c, 401, "invalid_credentials", "用户名或密码错误")
			return
		}
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie("llm_auth_session", tok, int(d.SessionTTL.Seconds()), "/", "", d.CookieSecure, true)
		c.JSON(200, gin.H{"username": u.Username, "role": u.Role})
	})
	r.GET("/api/auth/me", d.require(false), func(c *gin.Context) { u, _ := c.Get("user"); c.JSON(200, u) })
	r.POST("/api/auth/logout", func(c *gin.Context) {
		if !sameOrigin(c) {
			errResp(c, 403, "csrf_origin", "请求来源不合法")
			return
		}
		if v, e := c.Cookie("llm_auth_session"); e == nil {
			_ = d.Accounts.Sessions.Delete(c, auth.DigestSessionToken(v))
		}
		c.SetSameSite(http.SameSiteStrictMode)
		c.SetCookie("llm_auth_session", "", -1, "/", "", d.CookieSecure, true)
		c.Status(204)
	})
	r.GET("/api/resources/a", d.require(false), func(c *gin.Context) { c.JSON(200, gin.H{"resource": "A"}) })
	r.GET("/api/resources/b", d.require(true), func(c *gin.Context) { c.JSON(200, gin.H{"resource": "B"}) })
	if d.WebDistDir != "" {
		r.Static("/assets", d.WebDistDir+"/assets")
		r.NoRoute(func(c *gin.Context) {
			p := d.WebDistDir + "/index.html"
			if _, e := os.Stat(p); e == nil {
				c.File(p)
			} else {
				c.Status(404)
			}
		})
	}
	return r
}
func sameOrigin(c *gin.Context) bool {
	o := c.GetHeader("Origin")
	if o == "" {
		return c.GetString("app_env") == "test"
	}
	return o == "http://"+c.Request.Host || o == "https://"+c.Request.Host
}
func errResp(c *gin.Context, status int, code, message string) {
	c.JSON(status, gin.H{"error": gin.H{"code": code, "message": message}})
}
func (d Dependencies) require(admin bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		v, e := c.Cookie("llm_auth_session")
		if e != nil {
			errResp(c, 401, "unauthorized", "请先登录")
			c.Abort()
			return
		}
		u, e := d.Accounts.Sessions.UserByDigest(c, auth.DigestSessionToken(v), time.Now())
		if e != nil {
			errResp(c, 401, "unauthorized", "请先登录")
			c.Abort()
			return
		}
		if admin && u.Role != domain.RoleAdmin {
			errResp(c, 403, "forbidden", "没有访问权限")
			c.Abort()
			return
		}
		c.Set("user", gin.H{"id": u.ID, "username": u.Username, "role": u.Role})
		c.Next()
	}
}
