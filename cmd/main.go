package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"install-platform/internal/config"
	"install-platform/internal/database"
	"install-platform/internal/handlers"
	"install-platform/internal/middleware"
	"install-platform/internal/models"
	"install-platform/internal/services"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func main() {
	var (
		basePath   = flag.String("base", "/opt/local-edr", "Base installation path")
		configPath = flag.String("config", "config.yaml", "Configuration file path")
		debug      = flag.Bool("debug", false, "Enable debug mode")
	)
	flag.Parse()

	log.Println("🚀 正在启动 EDR 安装平台...")

	// Load configuration
	log.Printf("📖 加载配置文件: %s", *configPath)
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Fatalf("❌ 配置文件加载失败: %v", err)
	}
	log.Printf("✅ 配置加载成功 - 服务器: %s:%d, 数据库: %s",
		cfg.Server.Host, cfg.Server.Port, cfg.Database.MongoDB.Database)

	// Set Gin mode
	if !*debug {
		gin.SetMode(gin.ReleaseMode)
		log.Println("🔧 运行模式: Release")
	} else {
		log.Println("🔧 运行模式: Debug")
	}

	// Initialize MongoDB
	log.Println("💾 正在连接 MongoDB...")
	mongoDB, err := database.NewMongoDB(cfg)
	if err != nil {
		log.Fatalf("❌ MongoDB 连接失败: %v", err)
	}
	log.Printf("✅ MongoDB 连接成功: %s", cfg.Database.MongoDB.URI)

	defer func() {
		// 4. 关闭连接（在程序退出时执行）
		log.Println("🔌 正在关闭 MongoDB 连接...")
		closeCtx, closeCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer closeCancel()
		if err := mongoDB.Close(closeCtx); err != nil {
			log.Printf("⚠️  MongoDB 连接关闭失败: %v", err)
		} else {
			log.Println("✅ MongoDB 连接已关闭")
		}
	}()

	// Initialize services
	log.Println("⚙️  正在初始化服务...")
	installService := services.NewInstallService(mongoDB)
	packageService := services.NewPackageService(*basePath)
	buildService := services.NewBuildService(mongoDB)
	projectService := services.NewProjectService(mongoDB)
	serverService := services.NewServerService(mongoDB)
	environmentService := services.NewEnvironmentService(mongoDB)
	userService := services.NewUserService(mongoDB)
	log.Println("✅ 所有服务初始化完成")

	// Initialize default servers if needed
	log.Println("⏳ 正在检查并初始化服务器...")
	initializeDefaultServers(serverService)
	log.Println("✅ 服务器检查完成")

	// Initialize default environments if needed
	log.Println("⏳ 正在检查并初始化环境...")
	initializeDefaultEnvironments(environmentService)
	log.Println("✅ 环境检查完成")

	// Initialize default admin user if needed
	log.Println("⏳ 正在检查并初始化默认管理员...")
	if err := userService.EnsureDefaultAdmin(); err != nil {
		log.Printf("⚠️  初始化默认管理员失败: %v", err)
	} else {
		log.Println("✅ 管理员检查完成")
	}

	// Create Gin router
	router := gin.Default()

	// Session middleware (使用 cookie 存储)
	// Use session key from environment or generate a secure default
	sessionKey := os.Getenv("SESSION_SECRET_KEY")
	if sessionKey == "" {
		sessionKey = "edr-secret-key-change-in-production" // Fallback for development
	}
	store := cookie.NewStore([]byte(sessionKey))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   86400, // 1 天
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	router.Use(sessions.Sessions("edr-session", store))

	// Apply middleware
	router.Use(middleware.CORS())
	router.Use(middleware.Recovery())
	if *debug {
		router.Use(middleware.Logger())
	}
	router.Use(middleware.RequestID())

	// // Load HTML templates
	// router.LoadHTMLGlob("web/templates/*")

	// // Serve static files
	// router.Static("/static", "./web/static")

	// Login routes (不需要认证)
	router.GET("/login", handlers.LoginPage())
	router.POST("/api/login", handlers.Login(userService))
	router.GET("/api/logout", handlers.Logout())

	// API routes (需要认证)
	api := router.Group("/api")
	api.Use(middleware.RequireAuth())
	{
		// System status
		api.GET("/status", handlers.GetStatus(installService))
		api.GET("/system-info", handlers.GetSystemInfo(installService))

		// System management
		api.GET("/system/info", handlers.GetSystemInfoAPI())
		api.GET("/system/stats", handlers.GetSystemStats(userService, projectService, buildService))
		api.PUT("/system/config", handlers.UpdateSystemConfig())
		api.GET("/system/health", handlers.HealthCheck())

		// Legacy Installation (保留兼容)
		api.POST("/install", handlers.Install(installService))
		api.GET("/install-progress", handlers.GetInstallProgress(installService))
		api.POST("/install/cancel", handlers.CancelInstall(installService))

		// Remote Installation (新版远程安装)
		api.POST("/install/start", handlers.StartRemoteInstall(installService, serverService, projectService))
		api.GET("/install/status/:id", handlers.GetInstallStatus(installService))
		api.POST("/install/cancel-remote", handlers.CancelRemoteInstall(installService))
		api.GET("/install/history", handlers.GetInstallHistories(installService))
		api.GET("/install/log/:id", handlers.GetInstallLog(installService))
		api.DELETE("/install/history/:id", handlers.DeleteInstallHistory(installService))
		api.GET("/install/generate-cmd", handlers.GenerateInstallCommand(installService, projectService, serverService, environmentService))
		api.GET("/install/logs/stream", handlers.StreamInstallLogs(installService))

		// Configuration
		api.GET("/config", handlers.GetConfig(installService))
		api.POST("/config", handlers.SaveConfig(installService))

		// Logs
		api.GET("/logs", handlers.GetLogs(installService))
		api.GET("/logs/stream", handlers.StreamLogs(installService))

		// Packages
		api.GET("/packages", handlers.GetPackages(packageService))
		api.POST("/packages/upload", handlers.UploadPackage(packageService))
		api.GET("/packages/:id", handlers.GetPackageDetail(packageService))

		// Build operations
		api.POST("/build/start", handlers.StartBuild(buildService))
		api.POST("/build/rebuild", handlers.RebuildProject(buildService))
		api.GET("/build/status/:id", handlers.GetBuildStatus(buildService))
		api.GET("/build/progress", handlers.GetBuildProgress(buildService))
		api.POST("/build/cancel", handlers.CancelBuild(buildService))
		api.GET("/build/logs", handlers.GetBuildLogs(buildService))
		api.GET("/build/logs/stream", handlers.StreamBuildLogs(buildService))
		api.GET("/build/logs/ws", handlers.StreamBuildWS(buildService))
		api.GET("/build/history/:project", handlers.GetBuildHistory(buildService))
		api.DELETE("/build/history/:id", handlers.DeleteBuildHistory(buildService))
		//日志下载不可用

		// Project configuration
		api.GET("/projects", handlers.GetProjects(projectService))
		api.POST("/projects", handlers.AddProject(projectService))
		api.PUT("/projects", handlers.SaveAllProjects(projectService))
		api.GET("/projects/yaml", handlers.GetProjectsFromYAML(projectService))
		api.GET("/projects/:name", handlers.GetProject(projectService))
		api.PUT("/projects/:name", handlers.UpdateProject(projectService))
		api.DELETE("/projects/:name", handlers.DeleteProject(projectService))
		api.GET("/projects/:name/git-info", handlers.GetProjectGitInfo(projectService))
		api.POST("/projects/:name/update-code", handlers.UpdateProjectCode(projectService, serverService))
		api.GET("/projects/:name/remote-yaml", handlers.GetRemoteProjectsYAML(projectService, serverService))
		api.GET("/projects/:name/remote-yaml/parsed", handlers.GetRemoteProjectsYAMLParsed(projectService, serverService))
		api.PUT("/projects/:name/remote-yaml", handlers.SaveRemoteProjectsYAML(projectService, serverService))
		api.GET("/projects/:name/git-refs", handlers.GetRemoteGitBranchesAndTags(projectService, serverService))

		// Servers
		api.GET("/servers", handlers.GetServers(serverService))
		api.GET("/servers/:id/login-helper", handlers.GetServerLoginHelper(serverService))
		api.GET("/servers/:id/terminal/ws", handlers.StreamServerTerminal(serverService))
		api.POST("/servers", middleware.RequireOperator(), handlers.AddServer(serverService))
		api.PUT("/servers/:id", middleware.RequireOperator(), handlers.UpdateServer(serverService))
		api.POST("/servers/:id/test", handlers.TestServer(serverService))
		api.DELETE("/servers/:id", middleware.RequireAdmin(), handlers.DeleteServer(serverService))

		// Environments
		api.GET("/environments", handlers.GetEnvironments(environmentService))
		api.GET("/environments/:id", handlers.GetEnvironment(environmentService))
		api.POST("/environments", middleware.RequireOperator(), handlers.AddEnvironment(environmentService))
		api.PUT("/environments/:id", middleware.RequireOperator(), handlers.UpdateEnvironment(environmentService))
		api.DELETE("/environments/:id", middleware.RequireAdmin(), handlers.DeleteEnvironment(environmentService))

		// Users - 当前用户和角色接口（不需要管理员权限）
		api.GET("/user/current", handlers.GetCurrentUser(userService))
		api.GET("/user/roles", handlers.GetRoles(userService))

		// Users - 用户管理需要管理员权限
		api.GET("/users", middleware.RequireAdmin(), handlers.GetUsers(userService))
		api.GET("/users/:id", middleware.RequireAdmin(), handlers.GetUser(userService))
		api.POST("/users", middleware.RequireAdmin(), handlers.CreateUser(userService))
		api.PUT("/users/:id", middleware.RequireAdmin(), handlers.UpdateUser(userService))
		api.DELETE("/users/:id", middleware.RequireAdmin(), handlers.DeleteUser(userService))

		// Releases
		api.GET("/releases/proxy", handlers.ProxyReleasesJSON())
		api.GET("/releases/download", handlers.ProxyDownload())
		api.POST("/releases/manage/item", handlers.CreateReleaseItem(environmentService))
		api.PUT("/releases/manage/item", handlers.UpdateReleaseItem(environmentService))
		api.DELETE("/releases/manage/item", handlers.DeleteReleaseItem(environmentService))
	}

	// Start server with graceful shutdown
	addr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:           addr,
		Handler:        router,
		ReadTimeout:    10 * time.Second,
		WriteTimeout:   10 * time.Second,
		MaxHeaderBytes: 1 << 20,
	}

	// Start server in goroutine
	go func() {
		log.Println("")
		log.Println("========================================")
		log.Printf("🚀 EDR 安装平台启动成功！")
		log.Printf("📍 服务地址: http://%s", addr)
		log.Printf("🔧 安装目录: %s", *basePath)
		log.Println("========================================")
		log.Println("")

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ 服务启动失败: %v", err)
		}
	}()

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("")
	log.Println("⏸️  收到关闭信号，正在关闭服务器...")

	// Graceful shutdown with timeout
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("⚠️  服务器强制关闭: %v", err)
	} else {
		log.Println("✅ 服务器已优雅关闭")
	}

	log.Println("👋 EDR 安装平台已退出")
}

// getEnvOrDefault 获取环境变量值，如果不存在则返回默认值
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// initializeDefaultServers 初始化默认服务器（如果数据库为空）
func initializeDefaultServers(serverService *services.ServerService) {
	servers, err := serverService.GetServers()
	if err != nil {
		log.Printf("⚠️  检查现有服务器失败: %v", err)
		return
	}

	// 如果已有服务器，不需要初始化
	if len(servers) > 0 {
		log.Printf("✅ 数据库中已存在 %d 台服务器", len(servers))
		return
	}

	// 创建默认本地服务器
	defaultServer := &models.Server{
		Name:      "localhost",
		Host:      "127.0.0.1",
		Port:      22,
		User:      "root",
		KeyPath:   "",
		Password:  "",
		Status:    "online",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	err = serverService.AddServer(defaultServer)
	if err != nil {
		log.Printf("⚠️  创建默认服务器失败: %v", err)
		return
	}

	log.Println("✅ 已创建默认本地服务器: localhost (127.0.0.1:22)")
}

// initializeDefaultEnvironments 初始化默认环境（如果数据库为空）
func initializeDefaultEnvironments(envService *services.EnvironmentService) {
	environments, err := envService.GetEnvironments()
	if err != nil {
		log.Printf("⚠️  检查现有环境失败: %v", err)
		return
	}

	// 如果已有环境，不需要初始化
	if len(environments) > 0 {
		log.Printf("✅ 数据库中已存在 %d 个环境", len(environments))
		return
	}

	// 创建默认环境 - 从环境变量读取配置，提供默认值
	defaultEnv := &models.Environment{
		Name:        "默认环境",
		MinioURL:    getEnvOrDefault("DEFAULT_MINIO_URL", "http://alpha-oss.rongma.tech:9000"),
		AccessKey:   getEnvOrDefault("DEFAULT_MINIO_ACCESS_KEY", "BOE7OIKX386H8VI066NT"),
		SecretKey:   getEnvOrDefault("DEFAULT_MINIO_SECRET_KEY", "s4JhD0jyxjeOxe5L6GK+KcdjVgG2A3ZuceYZgekA"),
		Bucket:      getEnvOrDefault("DEFAULT_MINIO_BUCKET", "local-edr"),
		Region:      getEnvOrDefault("DEFAULT_MINIO_REGION", "us-east-1"),
		ArchiveName: getEnvOrDefault("DEFAULT_ARCHIVE_NAME", "local-edr_linux_amd64.tar.gz"),
		Description: "默认 MinIO 环境配置",
	}

	err = envService.AddEnvironment(defaultEnv)
	if err != nil {
		log.Printf("⚠️  创建默认环境失败: %v", err)
		return
	}

	log.Println("✅ 已创建默认环境: 默认环境")
}
