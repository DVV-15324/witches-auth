package routers

import (
	"fmt"
	"log"
	"time"

	"github.com/DVV-15324/witches-auth/cmd/server/core"
	pkg_middleware "github.com/DVV-15324/witches-auth/internal/auth/middleware"
	"github.com/DVV-15324/witches-auth/internal/shared/middleware"
	w_dpop "github.com/DVV-15324/witches-auth/pkg/dpop"
	w_handl "github.com/DVV-15324/witches/pkg/core/handler"
	w_utils "github.com/DVV-15324/witches/pkg/core/utils"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, core *core.CoreServices, modules *Modules) {
	// Middleware CORS
	r.Use(w_utils.Cors(core.Config))
	r.Use(middleware.TimingMiddleware(core.Logger, core.Config))
	// Auth middleware
	authMiddleware := pkg_middleware.AuthMiddleware(
		pkg_middleware.AuthDependencies{
			JWT:     core.JWT,
			Session: core.Session,
			Logger:  core.Logger,
			Core:    core,
			NonceValidator: func(nonce string) error {
				return w_dpop.VerifySignedNonce(
					[]byte(core.DPoPNonceSecret),
					nonce,
					2*time.Minute,
				)
			},
			ReplayCache: core.ReplayCache,
		},
	)
	core.Middleware = authMiddleware
	// Rate limit middleware
	rateLimitMiddleware := &middleware.LimitMiddleWare{}
	// Khởi tạo Swagger
	gen := initSwagger(r, core, rateLimitMiddleware)
	initModule(modules, gen)
	if err := gen.Save("swagger.json"); err != nil {
		log.Printf("Error saving swagger.json: %v", err)
	} else {
		log.Println("swagger.json generated successfully!")
	}
	// Swagger UI
	r.GET("/swagger/*any", w_handl.SwaggerUI())
	r.GET("/swagger.json", func(c *gin.Context) {
		c.Header("Content-Type", "application/json")
		c.String(200, gen.GenerateJSON())
	})

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})
}

func initSwagger(r *gin.Engine, core *core.CoreServices, rateLimitMiddleware *middleware.LimitMiddleWare) *w_handl.SwaggerGenerator {
	address := fmt.Sprintf("%s:%d", core.Config.Host, core.Config.Port)
	gen := w_handl.NewSwaggerGenerator("backend API", "1.0", address, "/")
	gen.SetEngine(r)
	gen.SetRateLimitMiddleware(rateLimitMiddleware)
	gen.SetRedisClient(core.Redis.GetClient())
	return gen
}

func initModule(modules *Modules, gen *w_handl.SwaggerGenerator) {
	gen.AddTag("v1", "API Version 1")
	gen.AddTag("auth", "Auth endpoints")
	modules.Auth.RegisterProtectedRoutes(gen)
	modules.Auth.RegisterPublicRoutes(gen)
	gen.AddTag("user", "User endpoints")
	modules.User.RegisterProtectedRoutes(gen)
	modules.User.RegisterPublicRoutes(gen)
	gen.AddTag("refresh", "Refresh endpoints")
	modules.Refresh.RegisterPublicRoutes(gen)
	modules.Refresh.RegisterProtectedRoutes(gen)

}
