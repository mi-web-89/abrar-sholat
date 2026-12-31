package api

import (
	"github.com/mi-web-89/abrar-sholat/api/handlers"
	"github.com/mi-web-89/abrar-sholat/api/middlewares"
	"github.com/mi-web-89/abrar-sholat/modules/auth"
	"github.com/mi-web-89/abrar-sholat/modules/users"
	appjwt "github.com/mi-web-89/abrar-sholat/pkg/jwt"

	zapMiddleware "github.com/gofiber/contrib/v3/zap"
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/helmet"
	"go.uber.org/zap"
)

type routeDeps struct {
	authHandler  handlers.Auth
	usersHandler handlers.Users
	jwtConfig    appjwt.Config
	corsConfig   middlewares.CORSConfig
	logger       *zap.Logger
}

func registerRoutes(app *fiber.App, deps routeDeps) {
	explicitRateLimits := map[string]middlewares.RateLimiterConfig{
		middlewares.RateLimitRouteKey(fiber.MethodPost, "/api/v1/auth/login"): {
			MaxLimit: 5,
		},
		middlewares.RateLimitRouteKey(fiber.MethodGet, "/api/v1/profile"): {
			MaxLimit: 50,
		},
	}

	logMiddleware := middlewares.LoggerConfig{Config: zapMiddleware.Config{
		Logger: deps.logger,
	}}

	jwtMiddleware := middlewares.JWTAuth(deps.jwtConfig)

	app.Use(logMiddleware.Init())
	app.Use(helmet.New())
	app.Use(deps.corsConfig.Init())
	app.Use(middlewares.DefaultRateLimiter(explicitRateLimits))

	authRoutes := app.Group("/api/v1/auth")
	authRoutes.Post("/register", middlewares.ValidateBody[auth.RegisterRequest](), deps.authHandler.Register)
	authRoutes.Post("/login",
		middlewares.ExplicitRateLimiter(explicitRateLimits, fiber.MethodPost, "/api/v1/auth/login"),
		middlewares.ValidateBody[auth.LoginRequest](),
		deps.authHandler.Login,
	)

	userRoutes := app.Group("/api/v1")
	userRoutes.Get("/profile",
		middlewares.ExplicitRateLimiter(explicitRateLimits, fiber.MethodGet, "/api/v1/profile"),
		jwtMiddleware,
		middlewares.VerifyToken(),
		deps.usersHandler.GetProfile,
	)
	userRoutes.Patch("/profile/edit",
		jwtMiddleware,
		middlewares.VerifyToken(),
		middlewares.ValidateBody[users.EditProfileRequest](),
		deps.usersHandler.EditProfile,
	)
}
