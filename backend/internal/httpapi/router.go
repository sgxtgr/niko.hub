package httpapi

import (
	"net/http"

	"niko-hub/core-service/internal/auth"
	"niko-hub/core-service/internal/domain"

	"github.com/gin-gonic/gin"
)

func NewRouter(handler *Handler, tokens *auth.TokenManager, trustedProxies, allowedOrigins []string, core04 *Core04, core03 *Core03) (*gin.Engine, error) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.UseRawPath = true
	if err := router.SetTrustedProxies(trustedProxies); err != nil {
		return nil, err
	}
	router.Use(gin.CustomRecovery(func(c *gin.Context, _ any) {
		if c.Writer.Written() {
			c.Abort()
			return
		}
		internalError(c)
	}), RequestID(), CORS(allowedOrigins), LimitRequestBody(1<<20))
	router.NoRoute(func(c *gin.Context) {
		abort(c, http.StatusNotFound, codeResourceNotFound, "route not found")
	})

	health := router.Group("/health")
	health.GET("/live", handler.Live)
	health.GET("/ready", handler.Ready)

	v1 := router.Group("/api/v1")
	authRoutes := v1.Group("/auth")
	authRoutes.POST("/register", RequireIdempotencyKey(), handler.Register)
	authRoutes.POST("/login", handler.Login)
	authRoutes.POST("/refresh", handler.Refresh)
	authRoutes.POST("/logout", handler.Logout)

	protected := v1.Group("")
	protected.Use(Authenticate(tokens))
	protected.GET("/me", handler.Me)
	protected.GET("/admin/probe", RequireRoles(domain.RoleAdmin), handler.AdminProbe)
	protected.GET("/users", RequireRoles(domain.RoleAdmin), handler.AdminProbe)
	if core04 != nil {
		core04.mount(protected)
	}
	if core03 != nil {
		core03.mount(protected)
	}

	return router, nil
}
