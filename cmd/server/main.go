// Package main 健身管理系统主入口
//
// @title 健身管理系统 API
// @version 1.0
// @description 个人健身管理系统的RESTful API文档
// @termsOfService http://swagger.io/terms/
//
// @contact.name API支持
// @contact.url http://www.example.com/support
// @contact.email support@example.com
//
// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html
//
// @host localhost:8080
// @BasePath /api
// @schemes http https
//
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
package main

import (
	"context"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/gym-management-system/configs"
	_ "github.com/gym-management-system/docs"
	"github.com/gym-management-system/internal/handler"
	"github.com/gym-management-system/internal/middleware"
	"github.com/gym-management-system/internal/model"
	"github.com/gym-management-system/internal/repository"
	"github.com/gym-management-system/internal/service"
	"github.com/gym-management-system/pkg/database"
	"github.com/redis/go-redis/v9"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/fx"
	"gorm.io/gorm"
)

func main() {
	log.Println("启动健身管理系统服务器...")

	// 创建FX应用
	app := fx.New(
		// 提供配置
		fx.Provide(configs.LoadConfig),

		// 提供数据库连接
		fx.Provide(database.InitDatabase),

		// 提供Redis连接（可选）
		fx.Provide(func(config *configs.Config) (*redis.Client, error) {
			client, err := database.InitRedis(config)
			if err != nil {
				log.Printf("警告: Redis初始化失败: %v", err)
				return nil, nil // 返回nil，允许应用继续运行
			}
			return client, nil
		}),

		// 提供Redis缓存服务
		fx.Provide(func(client *redis.Client) *database.RedisCache {
			if client == nil {
				return nil
			}
			return database.NewRedisCache(client)
		}),

		// 数据库自动迁移
		fx.Invoke(func(db *gorm.DB) error {
			return db.AutoMigrate(
				&model.User{},
				&model.Exercise{},
				&model.WorkoutSession{},
				&model.WorkoutDetail{},
				&model.WorkoutTemplate{},
				&model.BodyMetric{},
				&model.MainPlan{},
				&model.SpecificPlan{},
			)
		}),

		// 设置Gin模式
		fx.Invoke(func(config *configs.Config) {
			if config.Server.Env == "production" {
				gin.SetMode(gin.ReleaseMode)
			}
		}),

		// 提供仓库
		fx.Provide(repository.NewUserRepository),
		fx.Provide(repository.NewExerciseRepository),
		fx.Provide(repository.NewWorkoutRepository),
		fx.Provide(repository.NewPlanRepository),
		fx.Provide(repository.NewAnalyticsRepository),

		// 提供服务
		fx.Provide(func(exerciseRepo *repository.ExerciseRepository) *service.ExerciseService {
			return service.NewExerciseService(exerciseRepo)
		}),
		fx.Provide(func(workoutRepo *repository.WorkoutRepository, exerciseRepo *repository.ExerciseRepository, cache *database.RedisCache) *service.WorkoutService {
			return service.NewWorkoutService(workoutRepo, exerciseRepo, cache)
		}),
		fx.Provide(func(planRepo repository.PlanRepository, analyticsRepo *repository.AnalyticsRepository, cache *database.RedisCache) service.PlanService {
		return service.NewPlanService(planRepo, analyticsRepo, cache)
	}),
		fx.Provide(func(analyticsRepo *repository.AnalyticsRepository) *service.AnalyticsService {
			return service.NewAnalyticsService(analyticsRepo)
		}),
		fx.Provide(func(planRepo repository.PlanRepository, workoutRepo *repository.WorkoutRepository, exerciseRepo *repository.ExerciseRepository, cache *database.RedisCache) service.RecommendationService {
			return service.NewRecommendationService(planRepo, workoutRepo, exerciseRepo, cache)
		}),
		fx.Provide(func(userRepo *repository.UserRepository, recommendationService service.RecommendationService, config *configs.Config) *service.UserService {
			return service.NewUserService(userRepo, recommendationService, config)
		}),

		// 提供处理器
		fx.Provide(handler.NewUserHandler),
		fx.Provide(handler.NewExerciseHandler),
		fx.Provide(handler.NewWorkoutHandler),
		fx.Provide(handler.NewPlanHandler),
		fx.Provide(handler.NewAnalyticsHandler),
		fx.Provide(handler.NewRecommendationHandler),

		// 初始化路由
		fx.Invoke(setupRouter),
	)

	// 运行应用
	if err := app.Start(context.Background()); err != nil {
		log.Fatalf("应用启动失败: %v", err)
	}

	// 等待应用退出
	select {}
}

// setupRouter 初始化路由
func setupRouter(
	lifecycle fx.Lifecycle,
	config *configs.Config,
	userHandler *handler.UserHandler,
	exerciseHandler *handler.ExerciseHandler,
	workoutHandler *handler.WorkoutHandler,
	planHandler *handler.PlanHandler,
	analyticsHandler *handler.AnalyticsHandler,
	recommendationHandler *handler.RecommendationHandler,
) {
	// 创建Gin路由器
	r := gin.Default()

	// 添加CORS中间件
	r.Use(func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", config.CORS.AllowedOrigins)
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT, DELETE")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}

		c.Next()
	})

	// 注册路由
	api := r.Group("/api")
	{
		// 公共路由
		api.POST("/register", userHandler.Register)
		api.POST("/login", userHandler.Login)

		// 受保护路由（需要JWT认证）
		protected := api.Group("/")
		protected.Use(middleware.JWTAuthMiddleware(config))
		{
			// 用户路由
			protected.GET("/profile", userHandler.GetProfile)
			protected.PUT("/profile", userHandler.UpdateProfile)

			// 动作路由（受保护，以便返回自定义动作）
			protected.GET("/exercises", exerciseHandler.GetExercises)
			protected.GET("/exercises/:id", exerciseHandler.GetExerciseByID)

			// 自定义动作路由
			protected.GET("/exercises/custom", exerciseHandler.GetCustomExercises)
			protected.POST("/exercises", exerciseHandler.CreateExercise)
			protected.PUT("/exercises/:id", exerciseHandler.UpdateExercise)
			protected.DELETE("/exercises/:id", exerciseHandler.DeleteExercise)

			// 训练会话路由
			protected.POST("/workouts", workoutHandler.CreateSession)
			protected.GET("/workouts", workoutHandler.GetAllSessions)
			protected.GET("/workouts/:id", workoutHandler.GetSession)
			protected.PUT("/workouts/:id", workoutHandler.UpdateSession)
			protected.DELETE("/workouts/:id", workoutHandler.DeleteSession)

			// 训练模板路由
			protected.POST("/workout-templates", workoutHandler.CreateTemplate)
			protected.GET("/workout-templates", workoutHandler.GetAllTemplates)
			protected.GET("/workout-templates/:id", workoutHandler.GetTemplate)
			protected.PUT("/workout-templates/:id", workoutHandler.UpdateTemplate)
			protected.DELETE("/workout-templates/:id", workoutHandler.DeleteTemplate)

			// 主要计划路由
			protected.POST("/plans/main", planHandler.CreateMainPlan)
			protected.GET("/plans/main", planHandler.GetMainPlan)
			protected.PUT("/plans/main", planHandler.UpdateMainPlan)
			protected.DELETE("/plans/main", planHandler.DeleteMainPlan)

			// 具体计划路由
			protected.POST("/plans/specific", planHandler.CreateSpecificPlan)
			protected.GET("/plans/specific", planHandler.GetSpecificPlan)
			protected.PUT("/plans/specific", planHandler.UpdateSpecificPlan)
			protected.DELETE("/plans/specific", planHandler.DeleteSpecificPlan)

			// 数据分析路由
			protected.POST("/body-metrics", analyticsHandler.CreateBodyMetric)
			protected.GET("/body-metrics", analyticsHandler.GetBodyMetrics)
			protected.GET("/body-metrics/:id", analyticsHandler.GetBodyMetricByID)
			protected.PUT("/body-metrics/:id", analyticsHandler.UpdateBodyMetric)
			protected.DELETE("/body-metrics/:id", analyticsHandler.DeleteBodyMetric)
			protected.GET("/progress/strength", analyticsHandler.GetStrengthProgress)
			protected.GET("/progress/frequency", analyticsHandler.GetTrainingFrequency)
			protected.GET("/achievements", analyticsHandler.GetAchievements)
			protected.GET("/personal-bests", analyticsHandler.GetPersonalBests)

			// 智能推荐路由
			protected.GET("/recommendations", recommendationHandler.GetRecommendations)
			protected.POST("/recommendations/initial-templates", recommendationHandler.CreateInitialTemplates)
		}
	}

	// 添加根路径处理器 - 重定向到登录页面
	r.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/html/login.html")
	})

	// 从web目录提供静态文件
	r.Static("/web", "./web")
	// 从html目录提供静态文件
	r.Static("/html", "./html")

	// Swagger文档路由
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// 服务器地址
	addr := ":" + config.Server.Port

	// 注册生命周期钩子
	lifecycle.Append(fx.Hook{
		OnStart: func(context.Context) error {
			log.Printf("服务器正在端口 %s 上启动...", config.Server.Port)
			log.Printf("服务器配置: %+v", config.Server)
			log.Printf("数据库配置: %+v", config.Database)
			log.Printf("DSN: %s", config.Database.DSN())
			log.Printf("尝试在 %s 上运行服务器", addr)

			// 在goroutine中启动服务器，避免阻塞
			go func() {
				if err := r.Run(addr); err != nil {
					log.Fatalf("服务器启动失败: %v", err)
				}
			}()
			return nil
		},
		OnStop: func(context.Context) error {
			log.Println("服务器正在关闭...")
			return nil
		},
	})
}
