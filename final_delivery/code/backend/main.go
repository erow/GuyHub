package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"github.com/guyhub/guyhub-backend/controllers"
	"github.com/guyhub/guyhub-backend/middlewares"
)

var db *gorm.DB

func initDB() {
	// 加载环境变量
	err := godotenv.Load()
	if err != nil {
		log.Println("警告: 未找到.env文件，将使用环境变量配置")
	}

	dbDriver := os.Getenv("DB_DRIVER")
	if dbDriver == "" {
		dbDriver = "postgres" // 默认用PostgreSQL
	}

	if dbDriver == "sqlite" {
		// SQLite连接
		dbPath := os.Getenv("DB_PATH")
		if dbPath == "" {
			dbPath = "./guyhub.db"
		}
		db, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	} else {
		// PostgreSQL连接
		dsn := fmt.Sprintf("host=%s user=%s password=%s dbname=%s port=%s sslmode=disable TimeZone=Asia/Shanghai",
			os.Getenv("DB_HOST"),
			os.Getenv("DB_USER"),
			os.Getenv("DB_PASSWORD"),
			os.Getenv("DB_NAME"),
			os.Getenv("DB_PORT"),
		)
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
	}
	
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}
	log.Printf("数据库连接成功（驱动：%s）", dbDriver)
}

func main() {
	// 初始化数据库
	initDB()

	r := gin.Default()

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
			"message": "GuyHub Backend is running",
			"version": "v0.0.1",
		})
	})

	// 初始化控制器
	userController := controllers.NewUserController(db)
	repositoryController := controllers.NewRepositoryController(db)

	// API路由组
	v1 := r.Group("/api/v1")
	{
		// 用户模块路由
		userGroup := v1.Group("/user")
		{
			// 公开接口
			userGroup.POST("/register", userController.Register)
			userGroup.POST("/login", userController.Login)
			userGroup.POST("/refresh-token", userController.RefreshToken)
			
			// 需要认证的接口
			authGroup := userGroup.Group("").Use(middlewares.JWTAuth())
			{
				authGroup.POST("/logout", userController.Logout)
				authGroup.GET("/profile", userController.GetCurrentUser)
				authGroup.PUT("/profile", userController.UpdateUser)
				authGroup.PUT("/change-password", userController.ChangePassword)
				authGroup.POST("/send-verify-code", userController.SendEmailVerifyCode)
				authGroup.POST("/verify-email", userController.VerifyEmail)
			}
		}

		// 仓库模块路由
		repoGroup := v1.Group("/repo").Use(middlewares.JWTAuth())
		{
			repoGroup.POST("", repositoryController.CreateRepository)
			repoGroup.GET("", repositoryController.GetRepositoryList)
			repoGroup.GET("/starred", repositoryController.GetUserStarredRepositories)
			repoGroup.GET("/:id", repositoryController.GetRepositoryDetail)
			repoGroup.PUT("/:id", repositoryController.UpdateRepository)
			repoGroup.DELETE("/:id", repositoryController.DeleteRepository)
			repoGroup.POST("/:id/star", repositoryController.ToggleStarRepository)
			repoGroup.POST("/:id/fork", repositoryController.ForkRepository)
		}
	}

	// 启动服务
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
log.Printf("服务启动成功，监听端口: %s", port)
log.Fatal(r.Run(":" + port))
}

