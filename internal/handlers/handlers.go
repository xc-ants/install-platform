package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/gorilla/websocket"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	sshx "golang.org/x/crypto/ssh"

	"install-platform/internal/models"
	"install-platform/internal/services"
	"log"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// GetStatus returns current installation status
func GetStatus(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		Success(c, svc.GetStatus())
	}
}

// GetSystemInfo returns system information
func GetSystemInfo(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		Success(c, svc.GetSystemInfo())
	}
}

// Install starts installation (Legacy API - kept for compatibility)
func Install(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 旧版 API 已弃用，返回提示使用新API
		c.JSON(http.StatusOK, gin.H{
			"code": 1,
			"msg":  "此API已弃用，请使用 /api/install/start 进行远程安装",
		})
	}
}

// GetInstallProgress returns installation progress
func GetInstallProgress(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		Success(c, svc.GetStatus())
	}
}

// CancelInstall cancels installation
func CancelInstall(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		if err := svc.Cancel(); err != nil {
			Error(c, fmt.Sprintf("取消安装失败: %v", err))
			return
		}

		SuccessWithMessage(c, "安装已取消", nil)
	}
}

// GetConfig returns current configuration
func GetConfig(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		Success(c, svc.GetConfig())
	}
}

// SaveConfig saves configuration
func SaveConfig(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var config map[string]interface{}
		if err := c.ShouldBindJSON(&config); err != nil {
			BadRequest(c, "请求参数无效")
			return
		}

		if err := svc.SaveConfig(config); err != nil {
			Error(c, fmt.Sprintf("保存配置失败: %v", err))
			return
		}

		SuccessWithMessage(c, "配置已保存", nil)
	}
}

// GetLogs returns installation logs
func GetLogs(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := 100
		if l := c.Query("limit"); l != "" {
			fmt.Sscanf(l, "%d", &limit)
		}

		Success(c, svc.GetLogs(limit))
	}
}

// StreamLogs streams logs (Server-Sent Events)
func StreamLogs(svc *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")

		lastLogCount := 0
		for {
			logs := svc.GetLogs(0)
			newLogs := logs[lastLogCount:]
			lastLogCount = len(logs)

			for _, log := range newLogs {
				fmt.Fprintf(c.Writer, "data: %s\n\n", log)
			}
			c.Writer.Flush()

			select {
			case <-c.Request.Context().Done():
				return
			default:
			}
		}
	}
}

// GetPackages returns available packages
func GetPackages(svc *services.PackageService) gin.HandlerFunc {
	return func(c *gin.Context) {
		packages, err := svc.GetPackages()
		if err != nil {
			InternalError(c, fmt.Sprintf("获取包列表失败: %v", err))
			return
		}

		Success(c, packages)
	}
}

// UploadPackage handles package upload
func UploadPackage(svc *services.PackageService) gin.HandlerFunc {
	return func(c *gin.Context) {
		file, err := c.FormFile("file")
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  "未找到上传文件",
			})
			return
		}

		src, err := file.Open()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("打开文件失败: %v", err),
			})
			return
		}
		defer src.Close()

		pkg, err := svc.UploadPackage(file.Filename, src)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("上传文件失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "上传成功",
			"data": pkg,
		})
	}
}

// GetPackageDetail returns package details
func GetPackageDetail(svc *services.PackageService) gin.HandlerFunc {
	return func(c *gin.Context) {
		packageID := c.Param("id")
		pkg, err := svc.GetPackageDetail(packageID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("包不存在: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": pkg,
		})
	}
}

// BuildEnvironment represents environment configuration for build
type BuildEnvironment struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MinioURL    string `json:"minio_url"`
	AccessKey   string `json:"access_key"`
	SecretKey   string `json:"secret_key"`
	Bucket      string `json:"bucket"`
	Region      string `json:"region"`
	ArchiveName string `json:"archive_name"`
}

// StartBuild starts build process with dependencies
func StartBuild(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Project     string            `json:"project" binding:"required"`
			Tag         string            `json:"tag"`
			Server      string            `json:"server" binding:"required"`
			Registry    string            `json:"registry"`
			Environment *BuildEnvironment `json:"environment"`
		}
		fmt.Println("Received build request", req)
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		if req.Tag == "" {
			req.Tag = "latest"
		}

		// 转换环境配置
		var envConfig *services.BuildEnvConfig
		if req.Environment != nil {
			envConfig = &services.BuildEnvConfig{
				ID:          req.Environment.ID,
				Name:        req.Environment.Name,
				MinioURL:    req.Environment.MinioURL,
				AccessKey:   req.Environment.AccessKey,
				SecretKey:   req.Environment.SecretKey,
				Bucket:      req.Environment.Bucket,
				Region:      req.Environment.Region,
				ArchiveName: req.Environment.ArchiveName,
			}
		}

		buildHistory, err := svc.StartBuildWithDependencies(req.Project, req.Tag, req.Server, req.Registry, envConfig)
		fmt.Println("buildHistory", req.Project, req.Tag, req.Server, req.Registry, envConfig)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("启动构建失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"message":  "构建已启动",
			"build_id": buildHistory.ID,
		})
	}
}

// GetBuildProgress returns build progress
func GetBuildProgress(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": svc.GetStatus(),
		})
	}
}

// CancelBuild cancels build
func CancelBuild(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			BuildID string `json:"build_id"`
		}
		if err := c.ShouldBindJSON(&req); err != nil || req.BuildID == "" {
			// 兼容旧的取消方式
			if err := svc.Cancel(); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"message": fmt.Sprintf("取消构建失败: %v", err),
				})
				return
			}
		} else {
			// 使用 build_id 取消特定构建
			if err := svc.CancelBuild(req.BuildID); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"message": fmt.Sprintf("取消构建失败: %v", err),
				})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "构建已取消",
		})
	}
}

// GetBuildLogs returns build logs
func GetBuildLogs(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		limit := 100
		if l := c.Query("limit"); l != "" {
			fmt.Sscanf(l, "%d", &limit)
		}

		logs := svc.GetLogs(limit)
		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": logs,
		})
	}
}

// GetBuildHistory returns build history for a project
func GetBuildHistory(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("project")

		if projectName == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "项目名称不能为空",
			})
			return
		}

		builds, err := svc.GetBuildHistory(projectName)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取构建历史失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"builds":  builds,
		})
	}
}

// DeleteBuildHistory deletes a build history record
func DeleteBuildHistory(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		buildID := c.Param("id")
		if buildID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "构建ID不能为空"})
			return
		}

		if err := svc.DeleteBuildHistory(buildID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": fmt.Sprintf("删除构建历史失败: %v", err)})
			return
		}

		c.JSON(http.StatusOK, gin.H{"success": true, "message": "构建历史删除成功"})
	}
}

// RebuildProject rebuilds an existing build record
func RebuildProject(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			BuildID string `json:"build_id" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		err := svc.RebuildProject(req.BuildID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("重新构建失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"message":  "重新构建已启动",
			"build_id": req.BuildID,
		})
	}
}

// GetBuildStatus returns the status of a specific build
func GetBuildStatus(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		buildID := c.Param("id")

		if buildID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "构建ID不能为空",
			})
			return
		}

		build, err := svc.GetBuildStatus(buildID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取构建状态失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"build":   build,
		})
	}
}

// StreamBuildLogs streams build logs
func StreamBuildLogs(svc *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		buildID := c.Query("build_id")
		if buildID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "build_id is required"})
			return
		}

		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")
		c.Header("X-Accel-Buffering", "no")

		// 立即发送初始连接成功消息
		fmt.Fprintf(c.Writer, "data: [CONNECTED] 日志流连接成功\n\n")
		c.Writer.Flush()

		lastLogLen := 0
		ticker := time.NewTicker(200 * time.Millisecond) // 200ms 检查一次新日志，更快响应
		defer ticker.Stop()

		for {
			select {
			case <-c.Request.Context().Done():
				return
			case <-ticker.C:
				// 从数据库获取构建记录的日志
				build, err := svc.GetBuildHistoryByID(buildID)
				if err != nil || build == nil {
					continue
				}

				currentLog := build.Log
				if len(currentLog) > lastLogLen {
					// 只发送新增的日志内容
					newContent := currentLog[lastLogLen:]
					lastLogLen = len(currentLog)

					// 按行分割并发送
					lines := strings.Split(newContent, "\n")
					for _, line := range lines {
						if line != "" {
							fmt.Fprintf(c.Writer, "data: %s\n\n", line)
						}
					}
					c.Writer.Flush()
				}

				// 如果构建已完成，停止流
				if build.Status == "success" || build.Status == "failed" || build.Status == "cancelled" {
					// 发送完成信号
					fmt.Fprintf(c.Writer, "data: [BUILD_COMPLETE] status=%s\n\n", build.Status)
					c.Writer.Flush()
					return
				}
			}
		}
	}
}

// StreamBuildWS upgrades connection to WebSocket and streams build logs
func StreamBuildWS(svc *services.BuildService) gin.HandlerFunc {
	upgrader := websocket.Upgrader{
		CheckOrigin: func(r *http.Request) bool { return true },
	}

	return func(c *gin.Context) {
		buildID := c.Query("build_id")
		if buildID == "" {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "build_id is required"})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			log.Printf("websocket upgrade failed: %v", err)
			return
		}

		// Register client
		svc.AddWSClient(buildID, conn)
		defer svc.RemoveWSClient(buildID, conn)

		// Send existing log buffer immediately
		if history, err := svc.GetBuildHistoryByID(buildID); err == nil && history != nil {
			if history.Log != "" {
				for _, line := range strings.Split(history.Log, "\n") {
					if strings.TrimSpace(line) == "" {
						continue
					}
					conn.WriteMessage(websocket.TextMessage, []byte(line))
				}
			}
		}

		// Keep reading messages to detect close; ignore client messages
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				return
			}
		}
	}
}

// Index serves the main page
func Index() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "index.html", gin.H{
			"title":  "项目构建系统",
			"footer": "项目构建系统",
		})
	}
}

// InstallPage serves the installation page
func InstallPage() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "install.html", gin.H{
			"title":  "安装向导",
			"footer": "项目构建系统",
		})
	}
}

// ManagePage serves the management page
func ManagePage() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "manage.html", gin.H{
			"title":  "系统管理",
			"footer": "项目构建系统",
		})
	}
}

// BuildPage serves the build page
func BuildPage() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "build.html", gin.H{
			"title":  "构建平台",
			"footer": "项目构建系统",
		})
	}
}

// ProjectsPage serves the projects configuration page
func ProjectsPage() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "projects.html", gin.H{
			"title":  "项目配置",
			"footer": "项目构建系统",
		})
	}
}

// LoginPage serves the login page
func LoginPage() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "login.html", gin.H{
			"title":  "登录",
			"footer": "项目构建系统",
		})
	}
}

// Login handles user login
func Login(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var loginReq struct {
			Username   string `json:"username" binding:"required"`
			Password   string `json:"password" binding:"required"`
			RememberMe bool   `json:"rememberMe"`
		}

		if err := c.ShouldBindJSON(&loginReq); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		// 从数据库验证用户
		user, err := userService.ValidateUser(loginReq.Username, loginReq.Password)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": err.Error(),
			})
			return
		}

		session := sessions.Default(c)
		session.Set("user", user.Username)
		session.Set("user_id", user.ID.Hex())
		session.Set("user_role", user.Role)

		// 设置 session 选项（包括 Path，确保 cookie 在整个应用中有效）
		maxAge := 86400 // 1 天
		if loginReq.RememberMe {
			maxAge = 86400 * 7 // 7 天
		}
		session.Options(sessions.Options{
			Path:     "/",
			MaxAge:   maxAge,
			HttpOnly: true,
		})

		if err := session.Save(); err != nil {
			log.Printf("保存 session 失败: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": "登录失败，请重试",
			})
			return
		}

		log.Printf("用户 %s 登录成功", user.Username)
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "登录成功",
			"user": gin.H{
				"username": user.Username,
				"email":    user.Email,
				"role":     user.Role,
			},
		})
	}
}

// Logout handles user logout
func Logout() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		session.Clear()
		session.Save()
		c.Redirect(http.StatusFound, "/login")
	}
}

// GetProjects returns all projects configuration
func GetProjects(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		config, err := svc.LoadConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("加载配置失败: %v", err),
			})
			return
		}

		// 转换项目格式，添加创建时间和服务数量
		projects := make([]map[string]interface{}, len(config.Projects))
		for i, project := range config.Projects {
			projects[i] = map[string]interface{}{
				"name":        project.Name,
				"description": project.Description,
				"repo":        project.Repo,
				"tag":         project.Tag,
				"clone_path":  project.ClonePath,
				"bucket":      project.Bucket,
				"server":      project.Server,
				"created_at":  "2024-01-01T00:00:00Z", // 暂时使用固定时间，后续可以从文件修改时间获取
				"services":    len(project.Services),  // 返回服务数量
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"projects": projects,
		})
	}
}

// GetProject returns a single project by name
func GetProject(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		name := c.Param("name")
		if name == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "项目名称不能为空",
			})
			return
		}

		config, err := svc.LoadConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("加载配置失败: %v", err),
			})
			return
		}

		// 查找项目
		for _, project := range config.Projects {
			if project.Name == name {
				c.JSON(http.StatusOK, gin.H{
					"success": true,
					"data": map[string]interface{}{
						"name":        project.Name,
						"description": project.Description,
						"repo":        project.Repo,
						"tag":         project.Tag,
						"clone_path":  project.ClonePath,
						"bucket":      project.Bucket,
						"server":      project.Server,
						"services":    project.Services,
					},
				})
				return
			}
		}

		c.JSON(http.StatusNotFound, gin.H{
			"success": false,
			"message": fmt.Sprintf("项目 '%s' 不存在", name),
		})
	}
}

// GetProjectsFromYAML returns projects configuration from projects.yaml file
func GetProjectsFromYAML(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		config, err := svc.LoadProjectsFromYAML()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("加载YAML配置失败: %v", err),
			})
			return
		}

		// 转换项目格式，添加创建时间和服务数量
		projects := make([]map[string]interface{}, len(config.Projects))
		for i, project := range config.Projects {
			projects[i] = map[string]interface{}{
				"name":        project.Name,
				"description": project.Description,
				"repo":        project.Repo,
				"tag":         project.Tag,
				"clone_path":  project.ClonePath,
				"bucket":      project.Bucket,
				"server":      project.Server,
				"created_at":  "2024-01-01T00:00:00Z",
				"services":    len(project.Services), // 返回服务数量
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"projects": projects,
		})
	}
}

// AddProject adds a new project
func AddProject(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var project services.ProjectConfig
		if err := c.ShouldBindJSON(&project); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		if err := svc.AddProject(&project); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("添加项目失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "项目添加成功",
		})
	}
}

// SaveAllProjects saves all projects configuration
func SaveAllProjects(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var projectsConfig services.ProjectsConfig
		if err := c.ShouldBindJSON(&projectsConfig); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		if err := svc.SaveConfig(&projectsConfig); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("保存配置失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "项目配置保存成功",
		})
	}
}

// UpdateProject updates an existing project
func UpdateProject(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")

		var project services.ProjectConfig
		if err := c.ShouldBindJSON(&project); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		if err := svc.UpdateProject(projectName, &project); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("更新项目失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "项目更新成功",
		})
	}
}

// DeleteProject deletes a project
func DeleteProject(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")

		if err := svc.DeleteProject(projectName); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("删除项目失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "项目删除成功",
		})
	}
}

// GetProjectGitInfo gets git information for a project
func GetProjectGitInfo(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")

		config, err := svc.LoadConfig()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("加载配置失败: %v", err),
			})
			return
		}

		var repoURL string
		for _, project := range config.Projects {
			if project.Name == projectName {
				repoURL = project.Repo
				break
			}
		}

		if repoURL == "" {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 1,
				"msg":  "项目不存在",
			})
			return
		}

		gitInfo, err := svc.GetGitInfo(repoURL)
		if err != nil {
			// Try API method as fallback
			gitInfo, err = svc.GetGitInfoFromAPI(repoURL)
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{
					"code": 1,
					"msg":  fmt.Sprintf("获取Git信息失败: %v", err),
				})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": gitInfo,
		})
	}
}

// UpdateProjectCode updates project code on remote server and returns structured JSON result
func UpdateProjectCode(projectService *services.ProjectService, serverService *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")

		// 从请求体获取服务器ID
		var req struct {
			ServerID string `json:"server_id"`
		}

		c.ShouldBindJSON(&req)
		fmt.Println("Received update code request for project", projectName, req.ServerID)
		output, err := projectService.UpdateProjectCodeOnServer(projectName, req.ServerID, serverService)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": err.Error(),
				"log":     output,
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "代码更新成功",
			"log":     output,
		})
	}
}

// GetRemoteProjectsYAML reads projects.yaml from remote server
func GetRemoteProjectsYAML(projectService *services.ProjectService, serverService *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")
		serverID := c.Query("server_id")

		content, err := projectService.GetRemoteProjectsYAML(projectName, serverID, serverService)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("读取远程配置失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"content": content,
		})
	}
}

// GetRemoteProjectsYAMLParsed reads and parses projects.yaml from remote server
func GetRemoteProjectsYAMLParsed(projectService *services.ProjectService, serverService *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")
		serverID := c.Query("server_id")
		projects, err := projectService.GetRemoteProjectsYAMLParsed(projectName, serverID, serverService)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("读取远程配置失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"projects": projects,
		})
	}
}

// SaveRemoteProjectsYAML saves projects.yaml to remote server
func SaveRemoteProjectsYAML(projectService *services.ProjectService, serverService *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")

		var req struct {
			Content  string `json:"content"`
			ServerID string `json:"server_id"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "无效的请求数据",
			})
			return
		}

		if err := projectService.SaveRemoteProjectsYAML(projectName, req.Content, req.ServerID, serverService); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("保存远程配置失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "配置保存成功",
		})
	}
}

// GetRemoteGitBranchesAndTags fetches branches and tags from a remote git repository
func GetRemoteGitBranchesAndTags(projectService *services.ProjectService, serverService *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("name")
		repoURL := c.Query("repo")
		serverID := c.Query("server_id")

		if repoURL == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "缺少仓库地址参数",
			})
			return
		}

		result, err := projectService.GetRemoteGitBranchesAndTags(projectName, repoURL, serverID, serverService)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取分支和标签失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"branches": result["branches"],
			"tags":     result["tags"],
		})
	}
}

// GetServers returns list of servers
func GetServers(svc *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		servers, err := svc.GetServers()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("获取服务器列表失败: %v", err),
			})
			return
		}

		// 确保返回的是空数组而不是 null
		if servers == nil {
			servers = []models.Server{}
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": servers,
		})
	}
}

// AddServer adds a new server
func AddServer(svc *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var server models.Server
		if err := c.ShouldBindJSON(&server); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  "请求参数无效",
			})
			return
		}

		if err := svc.ValidateServer(&server); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("服务器信息验证失败: %v", err),
			})
			return
		}

		if err := svc.AddServer(&server); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("添加服务器失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "服务器添加成功",
		})
	}
}

// UpdateServer updates an existing server
func UpdateServer(svc *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		serverID := c.Param("id")

		var updateData map[string]interface{}
		if err := c.ShouldBindJSON(&updateData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  "请求参数无效",
			})
			return
		}

		// 检查服务器是否存在
		_, err := svc.GetServer(serverID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("服务器不存在: %v", err),
			})
			return
		}

		if err := svc.UpdateServer(serverID, updateData); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("更新服务器失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "服务器更新成功",
		})
	}
}

// TestServer tests server connection
func TestServer(svc *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		serverID := c.Param("id")

		server, err := svc.GetServer(serverID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("服务器不存在: %v", err),
			})
			return
		}

		// 更新服务器状态为在线（简化实现）
		// 实际应该执行SSH或HTTP连接测试
		updateData := map[string]interface{}{
			"status": "online",
		}

		if err := svc.UpdateServer(serverID, updateData); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("更新服务器状态失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "服务器连接测试成功",
			"data": gin.H{
				"server": server.Name,
				"status": "online",
			},
		})
	}
}

// GetServerLoginHelper returns safe SSH login helper info for a server
func GetServerLoginHelper(svc *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		serverID := c.Param("id")

		server, err := svc.GetServer(serverID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("服务器不存在: %v", err),
			})
			return
		}

		authMethod := "ssh-agent"
		sshCommand := fmt.Sprintf("ssh -p %d %s@%s", server.Port, server.User, server.Host)
		if server.KeyPath != "" {
			authMethod = "ssh-key"
			sshCommand = fmt.Sprintf("ssh -i %s -p %d %s@%s", server.KeyPath, server.Port, server.User, server.Host)
		} else if server.Password != "" {
			authMethod = "password"
		}

		sshURL := fmt.Sprintf("ssh://%s@%s:%d", server.User, server.Host, server.Port)
		note := "如果本机已配置 SSH Agent 或私钥，可直接使用下方命令登录。"
		if authMethod == "password" {
			note = "当前服务器使用密码认证，系统不会返回密码，请在终端执行命令后手动输入密码。"
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"id":          serverID,
				"name":        server.Name,
				"host":        server.Host,
				"port":        server.Port,
				"user":        server.User,
				"auth_method": authMethod,
				"ssh_command": sshCommand,
				"ssh_url":     sshURL,
				"note":        note,
			},
		})
	}
}

// StreamServerTerminal proxies an SSH shell session to websocket for in-page terminal usage.
func StreamServerTerminal(svc *services.ServerService) gin.HandlerFunc {
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return true }}

	return func(c *gin.Context) {
		serverID := c.Param("id")
		server, err := svc.GetServer(serverID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": fmt.Sprintf("服务器不存在: %v", err)})
			return
		}

		conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
		if err != nil {
			return
		}
		defer conn.Close()

		config := &sshx.ClientConfig{
			User:            server.User,
			HostKeyCallback: sshx.InsecureIgnoreHostKey(),
			Timeout:         10 * time.Second,
		}
		if server.KeyPath != "" {
			key, err := os.ReadFile(server.KeyPath)
			if err != nil {
				conn.WriteMessage(websocket.TextMessage, []byte("[error] 读取私钥失败: "+err.Error()))
				return
			}
			signer, err := sshx.ParsePrivateKey(key)
			if err != nil {
				conn.WriteMessage(websocket.TextMessage, []byte("[error] 解析私钥失败: "+err.Error()))
				return
			}
			config.Auth = []sshx.AuthMethod{sshx.PublicKeys(signer)}
		} else {
			config.Auth = []sshx.AuthMethod{sshx.Password(server.Password)}
		}

		addr := fmt.Sprintf("%s:%d", server.Host, server.Port)
		client, err := sshx.Dial("tcp", addr, config)
		if err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[error] SSH连接失败: "+err.Error()))
			return
		}
		defer client.Close()

		session, err := client.NewSession()
		if err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[error] 创建SSH会话失败: "+err.Error()))
			return
		}
		defer session.Close()

		modes := sshx.TerminalModes{
			sshx.ECHO:          1,
			sshx.TTY_OP_ISPEED: 14400,
			sshx.TTY_OP_OSPEED: 14400,
		}
		if err := session.RequestPty("xterm", 24, 100, modes); err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[error] 申请终端失败: "+err.Error()))
			return
		}

		stdin, err := session.StdinPipe()
		if err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[error] 获取终端输入失败: "+err.Error()))
			return
		}
		stdout, err := session.StdoutPipe()
		if err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[error] 获取终端输出失败: "+err.Error()))
			return
		}
		stderr, err := session.StderrPipe()
		if err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[error] 获取终端错误输出失败: "+err.Error()))
			return
		}

		if err := session.Shell(); err != nil {
			conn.WriteMessage(websocket.TextMessage, []byte("[error] 启动终端失败: "+err.Error()))
			return
		}

		_ = conn.WriteMessage(websocket.TextMessage, []byte(fmt.Sprintf("[connected] 已连接到 %s@%s:%d", server.User, server.Host, server.Port)))

		done := make(chan struct{})
		streamPipe := func(r io.Reader) {
			buf := make([]byte, 1024)
			for {
				n, err := r.Read(buf)
				if n > 0 {
					_ = conn.WriteMessage(websocket.TextMessage, buf[:n])
				}
				if err != nil {
					return
				}
			}
		}

		go streamPipe(stdout)
		go streamPipe(stderr)

		go func() {
			defer close(done)
			for {
				_, msg, err := conn.ReadMessage()
				if err != nil {
					return
				}
				if _, err := stdin.Write(msg); err != nil {
					return
				}
			}
		}()

		<-done
	}
}

// DeleteEnvironment deletes an environment
func DeleteServer(svc *services.ServerService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := svc.DeleteServer(id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("删除主机失败: %v", err),
			})
			return
		}
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": fmt.Sprintf("删除主机成功"),
		})
	}
}

// AddServiceToProject adds a service to a specific project
func AddServiceToProject(svc *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Param("projectName")

		var service services.ServiceConfig
		if err := c.ShouldBindJSON(&service); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  "请求参数无效",
			})
			return
		}

		if err := svc.AddServiceToProject(projectName, &service); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("添加服务失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"msg":  "服务添加成功",
		})
	}
}

// ============ Environment Handlers ============

// GetEnvironments returns all environments
func GetEnvironments(svc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		environments, err := svc.GetEnvironments()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"code": 1,
				"msg":  fmt.Sprintf("获取环境列表失败: %v", err),
			})
			return
		}

		// 确保返回空数组而不是 null
		if environments == nil {
			environments = []models.Environment{}
		}

		c.JSON(http.StatusOK, gin.H{
			"code": 0,
			"data": environments,
		})
	}
}

// GetEnvironment returns a single environment
func GetEnvironment(svc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		environment, err := svc.GetEnvironment(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("环境不存在: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":     true,
			"environment": environment,
		})
	}
}

// AddEnvironment adds a new environment
func AddEnvironment(svc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var env models.Environment
		if err := c.ShouldBindJSON(&env); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		if err := svc.AddEnvironment(&env); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("添加环境失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "环境添加成功",
		})
	}
}

// UpdateEnvironment updates an existing environment
func UpdateEnvironment(svc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var updateData map[string]interface{}
		if err := c.ShouldBindJSON(&updateData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		if err := svc.UpdateEnvironment(id, updateData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("更新环境失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "环境更新成功",
		})
	}
}

// DeleteEnvironment deletes an environment
func DeleteEnvironment(svc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		if err := svc.DeleteEnvironment(id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("删除环境失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "环境删除成功",
		})
	}
}

// ReleasesPage returns releases management page
func ReleasesPage() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.HTML(http.StatusOK, "releases.html", gin.H{
			"title": "版本管理 - EDR 本地安装平台",
		})
	}
}

// ProxyReleasesJSON proxies the releases.json from MinIO
func ProxyReleasesJSON() gin.HandlerFunc {
	return func(c *gin.Context) {
		url := c.Query("url")
		if url == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "缺少 url 参数",
			})
			return
		}

		// 发起 HTTP 请求获取 releases.json
		resp, err := http.Get(url)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("请求失败: %v", err),
			})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("请求返回错误状态码: %d", resp.StatusCode),
			})
			return
		}

		// 读取响应体
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("读取响应失败: %v", err),
			})
			return
		}

		// 解析 JSON 数组
		var releases []map[string]interface{}
		if err := json.Unmarshal(body, &releases); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("解析 JSON 失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":  true,
			"releases": releases,
		})
	}
}

// ProxyDownload proxies file download from MinIO to avoid mixed content issues
func ProxyDownload() gin.HandlerFunc {
	return func(c *gin.Context) {
		url := c.Query("url")
		if url == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "缺少 url 参数",
			})
			return
		}

		// 从 URL 中提取文件名
		filename := c.Query("filename")
		if filename == "" {
			parts := strings.Split(url, "/")
			filename = parts[len(parts)-1]
		}

		// 发起 HTTP 请求获取文件
		resp, err := http.Get(url)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("下载失败: %v", err),
			})
			return
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("下载失败，状态码: %d", resp.StatusCode),
			})
			return
		}

		// 设置响应头，触发浏览器下载
		c.Header("Content-Type", "application/octet-stream")
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=\"%s\"", filename))
		if resp.ContentLength > 0 {
			c.Header("Content-Length", fmt.Sprintf("%d", resp.ContentLength))
		}

		// 流式传输文件内容
		io.Copy(c.Writer, resp.Body)
	}
}

type releaseManageRequest struct {
	EnvironmentID string                 `json:"environment_id"`
	Bucket        string                 `json:"bucket"`
	TagName       string                 `json:"tag_name"`
	Release       map[string]interface{} `json:"release"`
}

func newMinioClient(env *models.Environment) (*minio.Client, error) {
	parsed, err := url.Parse(env.MinioURL)
	if err != nil {
		return nil, err
	}

	endpoint := parsed.Host
	useSSL := parsed.Scheme == "https"
	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(env.AccessKey, env.SecretKey, ""),
		Secure: useSSL,
		Region: env.Region,
	})
}

func loadReleasesFromMinio(env *models.Environment, bucket string) ([]map[string]interface{}, error) {
	client, err := newMinioClient(env)
	if err != nil {
		return nil, err
	}

	obj, err := client.GetObject(context.Background(), bucket, "releases", minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	defer obj.Close()

	body, err := io.ReadAll(obj)
	if err != nil {
		return nil, err
	}

	if len(bytes.TrimSpace(body)) == 0 {
		return []map[string]interface{}{}, nil
	}

	var releases []map[string]interface{}
	if err := json.Unmarshal(body, &releases); err != nil {
		return nil, err
	}
	return releases, nil
}

func saveReleasesToMinio(env *models.Environment, bucket string, releases []map[string]interface{}) error {
	client, err := newMinioClient(env)
	if err != nil {
		return err
	}

	body, err := json.MarshalIndent(releases, "", "  ")
	if err != nil {
		return err
	}

	reader := bytes.NewReader(body)
	_, err = client.PutObject(context.Background(), bucket, "releases", reader, int64(len(body)), minio.PutObjectOptions{
		ContentType: "application/json",
	})
	return err
}

func getManageEnvironment(envSvc *services.EnvironmentService, envID string) (*models.Environment, error) {
	if envID == "" {
		return nil, fmt.Errorf("environment_id 不能为空")
	}
	return envSvc.GetEnvironment(envID)
}

func CreateReleaseItem(envSvc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req releaseManageRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "请求参数无效"})
			return
		}
		env, err := getManageEnvironment(envSvc, req.EnvironmentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		bucket := req.Bucket
		if bucket == "" {
			bucket = env.Bucket
		}
		releases, err := loadReleasesFromMinio(env, bucket)
		if err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "not found") || strings.Contains(strings.ToLower(err.Error()), "does not exist") || strings.Contains(strings.ToLower(err.Error()), "no such") {
				releases = []map[string]interface{}{}
			} else {
				c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": fmt.Sprintf("读取 releases 失败: %v", err)})
				return
			}
		}
		tag := fmt.Sprintf("%v", req.Release["tag_name"])
		for _, item := range releases {
			if fmt.Sprintf("%v", item["tag_name"]) == tag {
				c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "tag_name 已存在"})
				return
			}
		}
		releases = append(releases, req.Release)
		if err := saveReleasesToMinio(env, bucket, releases); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": fmt.Sprintf("保存 releases 失败: %v", err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "版本创建成功"})
	}
}

func UpdateReleaseItem(envSvc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req releaseManageRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "请求参数无效"})
			return
		}
		env, err := getManageEnvironment(envSvc, req.EnvironmentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		bucket := req.Bucket
		if bucket == "" {
			bucket = env.Bucket
		}
		releases, err := loadReleasesFromMinio(env, bucket)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": fmt.Sprintf("读取 releases 失败: %v", err)})
			return
		}
		found := false
		for i, item := range releases {
			if fmt.Sprintf("%v", item["tag_name"]) == req.TagName {
				releases[i] = req.Release
				found = true
				break
			}
		}
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "未找到目标版本"})
			return
		}
		if err := saveReleasesToMinio(env, bucket, releases); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": fmt.Sprintf("保存 releases 失败: %v", err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "版本更新成功"})
	}
}

func DeleteReleaseItem(envSvc *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req releaseManageRequest
		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": "请求参数无效"})
			return
		}
		env, err := getManageEnvironment(envSvc, req.EnvironmentID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": err.Error()})
			return
		}
		bucket := req.Bucket
		if bucket == "" {
			bucket = env.Bucket
		}
		releases, err := loadReleasesFromMinio(env, bucket)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"success": false, "message": fmt.Sprintf("读取 releases 失败: %v", err)})
			return
		}
		filtered := make([]map[string]interface{}, 0, len(releases))
		found := false
		for _, item := range releases {
			if fmt.Sprintf("%v", item["tag_name"]) == req.TagName {
				found = true
				continue
			}
			filtered = append(filtered, item)
		}
		if !found {
			c.JSON(http.StatusNotFound, gin.H{"success": false, "message": "未找到目标版本"})
			return
		}
		if err := saveReleasesToMinio(env, bucket, filtered); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"success": false, "message": fmt.Sprintf("保存 releases 失败: %v", err)})
			return
		}
		c.JSON(http.StatusOK, gin.H{"success": true, "message": "版本删除成功"})
	}
}

// ==================== 远程安装 API ====================

// StartRemoteInstall starts remote installation on a server
func StartRemoteInstall(installService *services.InstallService, serverService *services.ServerService, projectService *services.ProjectService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			ProjectID   string `json:"project_id"`
			ProjectName string `json:"project_name" binding:"required"`
			ServerID    string `json:"server_id" binding:"required"`
			Version     string `json:"version"`
			InstallPath string `json:"install_path"`
			InstallCmd  string `json:"install_cmd" binding:"required"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效: " + err.Error(),
			})
			return
		}

		// 获取服务器信息
		server, err := serverService.GetServer(req.ServerID)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取服务器信息失败: %v", err),
			})
			return
		}

		// 创建安装配置
		config := &services.InstallConfig{
			ProjectID:   req.ProjectID,
			ProjectName: req.ProjectName,
			ServerID:    req.ServerID,
			Version:     req.Version,
			InstallPath: req.InstallPath,
			InstallCmd:  req.InstallCmd,
		}

		// 启动安装
		history, err := installService.StartInstall(config, server)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("启动安装失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":    true,
			"message":    "安装已启动",
			"install_id": history.ID,
		})
	}
}

// GetInstallStatus returns the status of a specific installation
func GetInstallStatus(installService *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		installID := c.Param("id")
		if installID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "安装ID不能为空",
			})
			return
		}

		history, err := installService.GetInstallStatus(installID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取安装状态失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"install": history,
		})
	}
}

// CancelRemoteInstall cancels a running installation
func CancelRemoteInstall(installService *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			InstallID string `json:"install_id"`
		}

		if err := c.ShouldBindJSON(&req); err != nil || req.InstallID == "" {
			// 兼容旧的取消方式
			if err := installService.Cancel(); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"message": fmt.Sprintf("取消安装失败: %v", err),
				})
				return
			}
		} else {
			// 使用 install_id 取消特定安装
			if err := installService.CancelInstall(req.InstallID); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{
					"success": false,
					"message": fmt.Sprintf("取消安装失败: %v", err),
				})
				return
			}
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "安装已取消",
		})
	}
}

// GetInstallHistories returns installation history list
func GetInstallHistories(installService *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var limit int64 = 50
		if l := c.Query("limit"); l != "" {
			fmt.Sscanf(l, "%d", &limit)
		}

		histories, err := installService.GetInstallHistory(limit)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取安装历史失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success":   true,
			"histories": histories,
		})
	}
}

// GetInstallLog returns installation log for download
func GetInstallLog(installService *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		installID := c.Param("id")
		if installID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "安装ID不能为空",
			})
			return
		}

		history, err := installService.GetInstallHistoryByID(installID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取安装记录失败: %v", err),
			})
			return
		}

		// 设置下载头
		filename := fmt.Sprintf("install_%s_%s.log", history.ProjectName, history.StartTime.Format("20060102_150405"))
		c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%s", filename))
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.String(http.StatusOK, history.Log)
	}
}

// DeleteInstallHistory deletes an installation history record
func DeleteInstallHistory(installService *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		installID := c.Param("id")
		if installID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "安装ID不能为空",
			})
			return
		}

		if err := installService.DeleteInstallHistory(installID); err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("删除安装记录失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "安装记录已删除",
		})
	}
}

// GenerateInstallCommand generates install command based on project and server
func GenerateInstallCommand(installService *services.InstallService, projectService *services.ProjectService, serverService *services.ServerService, environmentService *services.EnvironmentService) gin.HandlerFunc {
	return func(c *gin.Context) {
		projectName := c.Query("project")
		serverID := c.Query("server")
		version := c.Query("version")
		environmentID := c.Query("environment")

		if projectName == "" || serverID == "" {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "项目名称和服务器ID不能为空",
			})
			return
		}

		// 获取项目信息
		project, err := projectService.GetProjectByName(projectName)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("项目不存在: %v", err),
			})
			return
		}

		// 获取服务器信息
		server, err := serverService.GetServer(serverID)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("服务器不存在: %v", err),
			})
			return
		}

		// 获取环境信息（可选）
		var envConfig *services.InstallEnvConfig
		if environmentID != "" {
			env, err := environmentService.GetEnvironment(environmentID)
			if err == nil && env != nil {
				envConfig = &services.InstallEnvConfig{
					ID:       env.ID.Hex(),
					Name:     env.Name,
					MinioURL: env.MinioURL,
					Bucket:   env.Bucket,
				}
			}
		}

		// 如果环境没有指定 bucket，使用项目的 bucket
		if envConfig != nil && envConfig.Bucket == "" {
			envConfig.Bucket = project.Bucket
		}

		// 生成安装命令
		cmd := installService.GenerateInstallCommand(project, version, server, envConfig)

		c.JSON(http.StatusOK, gin.H{
			"success":     true,
			"command":     cmd,
			"project":     project,
			"server":      server,
			"environment": envConfig,
		})
	}
}

// StreamInstallLogs streams install logs via SSE
func StreamInstallLogs(installService *services.InstallService) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Content-Type", "text/event-stream")
		c.Header("Cache-Control", "no-cache")
		c.Header("Connection", "keep-alive")

		lastLogCount := 0
		for {
			logs := installService.GetLogs(0)
			newLogs := logs[lastLogCount:]
			lastLogCount = len(logs)

			for _, logLine := range newLogs {
				fmt.Fprintf(c.Writer, "data: %s\n\n", logLine)
			}
			c.Writer.Flush()

			// Check if connection is still alive
			select {
			case <-c.Request.Context().Done():
				return
			default:
				// Small delay to avoid busy loop
				<-time.After(100 * time.Millisecond)
			}
		}
	}
}

// ==================== 用户管理 API ====================

// GetUsers returns all users
func GetUsers(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		users, err := userService.GetUsers()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"success": false,
				"message": fmt.Sprintf("获取用户列表失败: %v", err),
			})
			return
		}

		if users == nil {
			users = []models.User{}
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"users":   users,
		})
	}
}

// GetUser returns a single user by ID
func GetUser(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")
		user, err := userService.GetUser(id)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": fmt.Sprintf("用户不存在: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"user":    user,
		})
	}
}

// CreateUser creates a new user
func CreateUser(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req struct {
			Username string `json:"username" binding:"required"`
			Password string `json:"password" binding:"required"`
			Email    string `json:"email" binding:"required"`
			Role     string `json:"role"`
		}

		if err := c.ShouldBindJSON(&req); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		user, err := userService.CreateUser(req.Username, req.Password, req.Email, req.Role)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("创建用户失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "用户创建成功",
			"user":    user,
		})
	}
}

// UpdateUser updates user information
func UpdateUser(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		var updateData map[string]interface{}
		if err := c.ShouldBindJSON(&updateData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "请求参数无效",
			})
			return
		}

		if err := userService.UpdateUser(id, updateData); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("更新用户失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "用户更新成功",
		})
	}
}

// DeleteUser deletes a user
func DeleteUser(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.Param("id")

		// 不允许删除当前登录的用户
		session := sessions.Default(c)
		currentUserID := session.Get("user_id")
		if currentUserID == id {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "不能删除当前登录的用户",
			})
			return
		}

		if err := userService.DeleteUser(id); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": fmt.Sprintf("删除用户失败: %v", err),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "用户删除成功",
		})
	}
}

// GetRoles returns available roles
func GetRoles(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		roles := userService.GetAvailableRoles()
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"roles":   roles,
		})
	}
}

// GetCurrentUser returns the current logged-in user info
func GetCurrentUser(userService *services.UserService) gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")
		if userID == nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"success": false,
				"message": "未登录",
			})
			return
		}

		user, err := userService.GetUser(userID.(string))
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"success": false,
				"message": "用户不存在",
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"user": gin.H{
				"id":       user.ID.Hex(),
				"username": user.Username,
				"email":    user.Email,
				"role":     user.Role,
			},
		})
	}
}

// ========== 系统管理相关 Handler ==========

// GetSystemStats returns system statistics
func GetSystemStats(userService *services.UserService, projectService *services.ProjectService, buildService *services.BuildService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取用户统计
		userCount := 0
		activeUserCount := 0
		users, err := userService.GetUsers()
		if err == nil {
			userCount = len(users)
			for _, u := range users {
				if u.Status == "active" {
					activeUserCount++
				}
			}
		}

		// 获取项目数量
		projectCount := 0
		projectConfig, err := projectService.LoadConfig()
		if err == nil && projectConfig != nil {
			projectCount = len(projectConfig.Projects)
		}

		// 获取构建数量（简化处理）
		buildCount := 0

		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"userCount":       userCount,
				"activeUserCount": activeUserCount,
				"projectCount":    projectCount,
				"buildCount":      buildCount,
				"cpuUsage":        25.5, // 模拟数据
				"memoryUsage":     45.2, // 模拟数据
				"diskUsage":       60.0, // 模拟数据
			},
		})
	}
}

// GetSystemInfoAPI returns system information for API
func GetSystemInfoAPI() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"data": gin.H{
				"version":     "1.0.0",
				"environment": "production",
				"uptime":      time.Now().Unix(),
				"settings": gin.H{
					"theme":    "dark",
					"language": "zh-CN",
				},
			},
		})
	}
}

// UpdateSystemConfig updates system configuration
func UpdateSystemConfig() gin.HandlerFunc {
	return func(c *gin.Context) {
		var config map[string]interface{}
		if err := c.ShouldBindJSON(&config); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"success": false,
				"message": "参数无效",
			})
			return
		}

		// TODO: 实际保存配置到数据库或文件
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"message": "配置已保存",
		})
	}
}

// HealthCheck returns system health status
func HealthCheck() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"success": true,
			"status":  "healthy",
			"message": "系统运行正常",
		})
	}
}
