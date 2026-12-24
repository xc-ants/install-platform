package services

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"sync"
	"time"

	"install-platform/internal/database"
	"install-platform/internal/models"

	"github.com/gorilla/websocket"
)

// BuildService handles build operations with dependency management
type BuildService struct {
	basePath       string
	mongoDB        *database.MongoDB
	isRunning      bool
	progress       int
	status         string
	currentStep    string
	currentBuildID string // 当前正在执行的构建 ID
	mu             sync.Mutex
	wsMutex        sync.Mutex
	wsWriteMutex   sync.Mutex
	wsClients      map[string]map[*websocket.Conn]struct{}
	logMutex       sync.Mutex
	logBuffer      []string
	config         map[string]interface{}
}

// NewBuildService creates a new build service
func NewBuildService(mongoDB *database.MongoDB) *BuildService {
	return &BuildService{
		// basePath:  basePath,
		mongoDB:   mongoDB,
		isRunning: false,
		progress:  0,
		status:    "ready",
		logBuffer: make([]string, 0),
	}
}

// appendBuildLog appends log lines to both the log string and memory buffer
func (s *BuildService) appendBuildLog(log *string, lines string) {
	*log += lines
	// 按行分割并添加到内存缓冲
	s.logMutex.Lock()
	for _, line := range strings.Split(lines, "\n") {
		if line != "" {
			s.logBuffer = append(s.logBuffer, line)
		}
	}
	s.logMutex.Unlock()
}

// AddWSClient registers a websocket client for a build ID
func (s *BuildService) AddWSClient(buildID string, conn *websocket.Conn) {
	s.wsMutex.Lock()
	defer s.wsMutex.Unlock()
	if s.wsClients == nil {
		s.wsClients = make(map[string]map[*websocket.Conn]struct{})
	}
	m, ok := s.wsClients[buildID]
	if !ok {
		m = make(map[*websocket.Conn]struct{})
		s.wsClients[buildID] = m
	}
	m[conn] = struct{}{}
}

// RemoveWSClient unregisters and closes a websocket client
func (s *BuildService) RemoveWSClient(buildID string, conn *websocket.Conn) {
	s.wsMutex.Lock()
	defer s.wsMutex.Unlock()
	if s.wsClients == nil {
		return
	}
	if m, ok := s.wsClients[buildID]; ok {
		if _, exists := m[conn]; exists {
			delete(m, conn)
			conn.Close()
		}
		if len(m) == 0 {
			delete(s.wsClients, buildID)
		}
	}
}

// broadcastToWS sends a line to all websocket clients of a build
func (s *BuildService) broadcastToWS(buildID, line string) {
	s.wsMutex.Lock()
	clients := s.wsClients[buildID]
	s.wsMutex.Unlock()
	if clients == nil {
		return
	}
	for conn := range clients {
		s.wsWriteMutex.Lock()
		if err := conn.WriteMessage(websocket.TextMessage, []byte(line)); err != nil {
			s.wsWriteMutex.Unlock()
			// remove failing client
			go s.RemoveWSClient(buildID, conn)
			continue
		}
		s.wsWriteMutex.Unlock()
	}
}

// syncLogToBuffer syncs the current log string to memory buffer (for initial log)
func (s *BuildService) syncLogToBuffer(log string) {
	s.logMutex.Lock()
	s.logBuffer = make([]string, 0)
	for _, line := range strings.Split(log, "\n") {
		if line != "" {
			s.logBuffer = append(s.logBuffer, line)
		}
	}
	s.logMutex.Unlock()
}

// updateBuildLog updates log in both memory buffer and database
func (s *BuildService) updateBuildLog(ctx context.Context, buildID string, log string, extraFields map[string]interface{}) {
	// 同步到内存缓冲
	s.syncLogToBuffer(log)

	// 更新数据库
	fields := map[string]interface{}{"log": log}
	for k, v := range extraFields {
		fields[k] = v
	}
	s.mongoDB.UpdateBuildHistory(ctx, buildID, fields)
}

// BuildEnvConfig represents environment configuration for build
type BuildEnvConfig struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	MinioURL    string `json:"minio_url"`
	AccessKey   string `json:"access_key"`
	SecretKey   string `json:"secret_key"`
	Bucket      string `json:"bucket"`
	Region      string `json:"region"`
	ArchiveName string `json:"archive_name"`
}

// StartBuildWithDependencies starts building a project with its dependencies
func (s *BuildService) StartBuildWithDependencies(projectName, tag, server, registry string, envConfig *BuildEnvConfig) (*database.BuildHistory, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Load project configuration from MongoDB
	projectService := NewProjectService(s.mongoDB)
	config, err := projectService.LoadConfig()
	if err != nil {
		return nil, fmt.Errorf("failed to load project config: %v", err)
	}

	// Find the project
	var project *ProjectConfig
	for _, p := range config.Projects {
		if p.Name == projectName {
			project = &p
			break
		}
	}

	if project == nil {
		return nil, fmt.Errorf("project '%s' not found", projectName)
	}

	// Get server info for fetching remote config
	serverService := NewServerService(s.mongoDB)

	// 从远程服务器获取服务列表
	dependentServices, serviceDetails := s.getRemoteServiceDetails(projectName, projectService, serverService)

	// Get server name
	serverName := ""
	if server != "" {
		servers, err := s.mongoDB.FindServers(ctx)
		if err == nil {
			for _, srv := range servers {
				if srv.ID.Hex() == server {
					serverName = srv.Name
					break
				}
			}
		}
	}

	// Get environment info
	environmentID := ""
	environmentName := ""
	if envConfig != nil {
		environmentID = envConfig.ID
		environmentName = envConfig.Name
	}

	// Create build history record
	buildHistory := &database.BuildHistory{
		ProjectName:     projectName,
		Tag:             tag,
		Branch:          project.Tag, // Use project's default branch
		Status:          "pending",
		Server:          server,
		ServerName:      serverName,
		Registry:        registry,
		Environment:     environmentID,
		EnvironmentName: environmentName,
		StartTime:       time.Now(),
		Services:        dependentServices,
		ServiceDetails:  serviceDetails,
		Log:             "",
	}

	// Insert build history
	err = s.mongoDB.InsertBuildHistory(ctx, buildHistory)
	if err != nil {
		return nil, fmt.Errorf("failed to create build history: %v", err)
	}

	// Start the build process asynchronously
	go s.executeBuild(buildHistory.ID, project, dependentServices, server, registry, envConfig)

	return buildHistory, nil
}

// executeSSHWithRealtimeLog executes SSH command with real-time log updates to database and memory buffer
func (s *BuildService) executeSSHWithRealtimeLog(ctx context.Context, buildID string, server *models.Server, command string, currentLog *string) (string, error) {
	var outputBuffer strings.Builder

	callback := func(line string) {
		outputBuffer.WriteString(line + "\n")
		*currentLog += line + "\n"

		// 同时更新内存缓冲（用于 SSE 实时读取）
		s.logMutex.Lock()
		s.logBuffer = append(s.logBuffer, line)
		s.logMutex.Unlock()

		// Update log in database every line for persistence
		s.mongoDB.UpdateBuildHistory(ctx, buildID, map[string]interface{}{"log": *currentLog})

		// 同步广播到已连接的 websocket 客户端（如果有）
		s.broadcastToWS(buildID, line)
	}

	output, err := executeSSHCommandWithCallback(server, command, callback)
	return output, err
}

// executeBuild executes the build process using remote Makefile
func (s *BuildService) executeBuild(buildID string, project *ProjectConfig, services []string, serverID, registry string, envConfig *BuildEnvConfig) {
	ctx := context.Background()
	startTime := time.Now()

	// 设置当前构建 ID 和清空日志缓冲
	s.mu.Lock()
	s.currentBuildID = buildID
	s.isRunning = true
	s.mu.Unlock()
	s.logMutex.Lock()
	s.logBuffer = make([]string, 0)
	s.logMutex.Unlock()

	// 构建结束时清理
	defer func() {
		s.mu.Lock()
		s.currentBuildID = ""
		s.isRunning = false
		s.mu.Unlock()
	}()

	// Get TAG from build history
	buildHistory, _ := s.mongoDB.FindBuildHistory(ctx, buildID)
	tag := "v1.0.0"
	if buildHistory != nil && buildHistory.Tag != "" {
		tag = buildHistory.Tag
	}

	// Build header
	log := "╔══════════════════════════════════════════════════════════════╗\n"
	log += "║                    项目构建系统                               ║\n"
	log += "╚══════════════════════════════════════════════════════════════╝\n\n"
	log += fmt.Sprintf("🚀 开始构建项目: %s\n", project.Name)
	log += fmt.Sprintf("📅 构建时间: %s\n", startTime.Format("2006-01-02 15:04:05"))
	log += fmt.Sprintf("🏷️  版本标签: %s\n", tag)
	log += "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━\n\n"

	// 同步初始日志到内存缓冲
	s.syncLogToBuffer(log)

	// Update status to building
	s.updateBuildLog(ctx, buildID, log, map[string]interface{}{"status": "building"})

	// Get server information
	var server *models.Server
	if serverID != "" {
		servers, err := s.mongoDB.FindServers(ctx)
		if err == nil {
			for i := range servers {
				if servers[i].ID.Hex() == serverID {
					server = &servers[i]
					break
				}
			}
		}
	}

	if server == nil {
		log += "❌ 错误: 未找到构建服务器配置\n"
		log += "   请先配置构建服务器后再执行构建\n"
		s.updateBuildLog(ctx, buildID, log, map[string]interface{}{
			"status":   "failed",
			"error":    "未找到构建服务器",
			"end_time": time.Now(),
		})
		return
	}

	// Log build configuration
	log += "📋 构建配置:\n"
	log += "────────────────────────────────────────\n"
	log += fmt.Sprintf("   项目名称: %s\n", project.Name)
	log += fmt.Sprintf("   版本标签: %s\n", tag)
	log += fmt.Sprintf("   构建服务器: %s\n", server.Name)
	log += fmt.Sprintf("   服务器地址: %s@%s:%d\n", server.User, server.Host, server.Port)
	if project.ClonePath != "" {
		log += fmt.Sprintf("   项目路径: %s\n", project.ClonePath)
	}
	// Log MinIO configuration if provided
	if envConfig != nil {
		log += "   MinIO 配置:\n"
		if envConfig.MinioURL != "" {
			log += fmt.Sprintf("      - Endpoint: %s\n", envConfig.MinioURL)
		}
		if envConfig.Bucket != "" {
			log += fmt.Sprintf("      - Bucket: %s\n", envConfig.Bucket)
		}
		if envConfig.AccessKey != "" {
			log += fmt.Sprintf("      - AccessKey: %s***\n", envConfig.AccessKey[:min(4, len(envConfig.AccessKey))])
		}
	}
	log += "────────────────────────────────────────\n\n"

	s.updateBuildLog(ctx, buildID, log, nil)

	// Determine project path
	projectPath := project.ClonePath
	if projectPath == "" {
		projectPath = fmt.Sprintf("/opt/projects/%s", project.Name)
	}

	// Step 1: Check project directory exists
	log += "📂 Step 1: 检查项目目录...\n"
	s.updateBuildLog(ctx, buildID, log, nil)

	checkCmd := fmt.Sprintf("test -d %s && echo 'exists' || echo 'not_exists'", projectPath)
	checkResult, err := executeSSHCommand(server, checkCmd)
	if err != nil || strings.TrimSpace(checkResult) == "not_exists" {
		log += fmt.Sprintf("   ❌ 项目目录不存在: %s\n", projectPath)
		log += "   请先更新代码后再执行构建\n"
		s.updateBuildLog(ctx, buildID, log, map[string]interface{}{
			"status":   "failed",
			"error":    "项目目录不存在",
			"end_time": time.Now(),
		})
		return
	}
	log += fmt.Sprintf("   ✅ 项目目录存在: %s\n\n", projectPath)
	s.updateBuildLog(ctx, buildID, log, nil)

	// Step 2: Execute make build-all TAG=xxx (编译所有镜像) - 实时日志
	log += fmt.Sprintf("🔨 Step 2: 编译所有镜像 (make build-all TAG=%s)...\n", tag)
	s.updateBuildLog(ctx, buildID, log, nil)

	buildCmd := fmt.Sprintf("cd %s && make build-all TAG=%s 2>&1", projectPath, tag)
	_, err = s.executeSSHWithRealtimeLog(ctx, buildID, server, buildCmd, &log)
	if err != nil {
		log += fmt.Sprintf("\n   ❌ 编译失败: %v\n", err)
		s.updateBuildLog(ctx, buildID, log, map[string]interface{}{
			"status":   "failed",
			"error":    fmt.Sprintf("make build-all failed: %v", err),
			"end_time": time.Now(),
		})
		return
	}
	log += "   ✅ 编译完成\n\n"
	s.updateBuildLog(ctx, buildID, log, nil)

	// Step 3: Execute make pull-docker (拉取Docker安装包) - 实时日志
	log += "🐳 Step 3: 拉取 Docker 安装包 (make pull-docker)...\n"
	s.updateBuildLog(ctx, buildID, log, nil)

	pullDockerCmd := fmt.Sprintf("cd %s && make pull-docker TAG=%s 2>&1", projectPath, tag)
	_, err = s.executeSSHWithRealtimeLog(ctx, buildID, server, pullDockerCmd, &log)
	if err != nil {
		log += fmt.Sprintf("\n   ⚠️ 拉取 Docker 安装包失败 (非致命): %v\n\n", err)
		// 继续执行，这不是致命错误
	} else {
		log += "   ✅ Docker 安装包拉取完成\n\n"
	}
	s.updateBuildLog(ctx, buildID, log, nil)

	// Step 4: Execute make package-all TAG=xxx (生成安装包) - 实时日志
	log += fmt.Sprintf("📦 Step 4: 生成安装包 (make package-all TAG=%s)...\n", tag)
	s.updateBuildLog(ctx, buildID, log, nil)

	packageCmd := fmt.Sprintf("cd %s && make package-all TAG=%s 2>&1", projectPath, tag)
	_, err = s.executeSSHWithRealtimeLog(ctx, buildID, server, packageCmd, &log)
	if err != nil {
		log += fmt.Sprintf("\n   ❌ 打包失败: %v\n", err)
		s.updateBuildLog(ctx, buildID, log, map[string]interface{}{
			"status":   "failed",
			"error":    fmt.Sprintf("make package-all failed: %v", err),
			"end_time": time.Now(),
		})
		return
	}
	log += "   ✅ 打包完成\n\n"
	s.updateBuildLog(ctx, buildID, log, nil)

	// Step 5: Execute make update-releases (更新 release 版本列表) - 实时日志
	log += "📝 Step 5: 更新版本列表 (make update-releases)...\n"
	s.updateBuildLog(ctx, buildID, log, nil)

	// Build the release command with MinIO parameters
	releaseCmd := fmt.Sprintf("cd %s && make push-releases TAG=%s", projectPath, tag)
	if envConfig != nil {
		if envConfig.MinioURL != "" {
			releaseCmd += fmt.Sprintf(" MINIO_ENDPOINT='%s'", envConfig.MinioURL)
		}
		if envConfig.AccessKey != "" {
			releaseCmd += fmt.Sprintf(" MINIO_ACCESS_KEY='%s'", envConfig.AccessKey)
		}
		if envConfig.SecretKey != "" {
			releaseCmd += fmt.Sprintf(" MINIO_SECRET_KEY='%s'", envConfig.SecretKey)
		}
		if envConfig.Bucket != "" {
			releaseCmd += fmt.Sprintf(" MINIO_BUCKET='%s'", envConfig.Bucket)
		}
	}
	releaseCmd += " 2>&1"

	_, err = s.executeSSHWithRealtimeLog(ctx, buildID, server, releaseCmd, &log)
	if err != nil {
		log += fmt.Sprintf("\n   ❌ 更新版本列表失败: %v\n", err)
		s.updateBuildLog(ctx, buildID, log, map[string]interface{}{
			"status":   "failed",
			"error":    fmt.Sprintf("make push-releases failed: %v", err),
			"end_time": time.Now(),
		})
		return
	}
	log += "   ✅ 版本列表更新完成\n\n"
	s.updateBuildLog(ctx, buildID, log, nil)

	// Step 6: Clean up (optional) - 实时日志
	log += "🧹 Step 6: 清理临时文件 (make clean)...\n"
	s.updateBuildLog(ctx, buildID, log, nil)

	cleanCmd := fmt.Sprintf("cd %s && make clean TAG=%s 2>&1", projectPath, tag)
	s.executeSSHWithRealtimeLog(ctx, buildID, server, cleanCmd, &log) // Ignore errors for cleanup
	log += "   ✅ 清理完成\n\n"

	// Build completed successfully
	endTime := time.Now()
	duration := endTime.Sub(startTime).Round(time.Second)

	log += "\n════════════════════════════════════════\n"
	log += "🟢 构建成功\n"
	log += fmt.Sprintf("⏱️  总耗时: %v\n", duration)
	log += fmt.Sprintf("🏁 完成时间: %s\n", endTime.Format("2006-01-02 15:04:05"))
	log += fmt.Sprintf("📦 安装包版本: %s\n", tag)
	log += "════════════════════════════════════════\n"

	s.updateBuildLog(ctx, buildID, log, map[string]interface{}{
		"status":   "success",
		"end_time": endTime,
	})
}

// min returns the minimum of two integers
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// getDependentServices returns the list of dependent services for a project
func (s *BuildService) getDependentServices(config *ProjectsConfig, projectName string) []string {
	var services []string

	// Find the project
	var project *ProjectConfig
	for _, p := range config.Projects {
		if p.Name == projectName {
			project = &p
			break
		}
	}

	if project == nil {
		return services
	}

	// Collect service names
	for _, service := range project.Services {
		services = append(services, service.Name)
	}

	return services
}

// getServiceDetails returns detailed service information for build history
func (s *BuildService) getServiceDetails(config *ProjectsConfig, projectName string) []database.BuildServiceInfo {
	var details []database.BuildServiceInfo

	// Find the project
	var project *ProjectConfig
	for _, p := range config.Projects {
		if p.Name == projectName {
			project = &p
			break
		}
	}

	if project == nil {
		return details
	}

	// Collect service details
	for _, service := range project.Services {
		details = append(details, database.BuildServiceInfo{
			Name:  service.Name,
			Repo:  service.Repo,
			Tag:   service.Tag,
			Image: service.Image,
		})
	}

	return details
}

// getRemoteServiceDetails fetches service details from remote server's projects.yaml
func (s *BuildService) getRemoteServiceDetails(projectName string, projectService *ProjectService, serverService *ServerService) ([]string, []database.BuildServiceInfo) {
	var serviceNames []string
	var serviceDetails []database.BuildServiceInfo

	// Try to get services from remote projects.yaml
	remoteProjects, err := projectService.GetRemoteProjectsYAMLParsed(projectName, "", serverService)
	if err != nil {
		// 如果获取失败，返回空列表
		return serviceNames, serviceDetails
	}

	// 从远程配置解析服务信息
	for _, proj := range remoteProjects {
		if name, ok := proj["name"].(string); ok && name != "" {
			serviceNames = append(serviceNames, name)

			// 构建服务详情
			detail := database.BuildServiceInfo{
				Name: name,
			}

			if repo, ok := proj["repo"].(string); ok {
				detail.Repo = repo
			}
			if tag, ok := proj["tag"].(string); ok {
				detail.Tag = tag
			}
			if image, ok := proj["image"].(string); ok {
				detail.Image = image
			}

			serviceDetails = append(serviceDetails, detail)
		}
	}

	return serviceNames, serviceDetails
}

// GetBuildHistory returns build history for a project
func (s *BuildService) GetBuildHistory(projectName string) ([]*database.BuildHistory, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	return s.mongoDB.FindBuildHistoryByProject(ctx, projectName)
}

// GetBuildHistoryByID returns a single build record by ID
// If this is the currently running build, return live log from memory buffer
func (s *BuildService) GetBuildHistoryByID(buildID string) (*database.BuildHistory, error) {
	// 检查是否是当前正在运行的构建
	s.mu.Lock()
	isCurrentBuild := s.currentBuildID == buildID && s.isRunning
	s.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	history, err := s.mongoDB.FindBuildHistory(ctx, buildID)
	if err != nil {
		return nil, err
	}

	// 如果是当前正在运行的构建，使用内存中的实时日志
	if isCurrentBuild && history != nil {
		s.logMutex.Lock()
		history.Log = strings.Join(s.logBuffer, "\n")
		s.logMutex.Unlock()
	}

	return history, nil
}

// DeleteBuildHistory deletes a build record by ID.
func (s *BuildService) DeleteBuildHistory(buildID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.DeleteBuildHistory(ctx, buildID)
}

// RebuildProject rebuilds an existing build record
func (s *BuildService) RebuildProject(buildID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get the existing build record
	buildHistory, err := s.mongoDB.FindBuildHistory(ctx, buildID)
	if err != nil {
		return fmt.Errorf("获取构建记录失败: %v", err)
	}

	if buildHistory == nil {
		return fmt.Errorf("构建记录不存在")
	}

	// Check if build is already running
	if buildHistory.Status == "building" {
		return fmt.Errorf("该构建正在进行中")
	}

	// Load project configuration
	projectService := NewProjectService(s.mongoDB)
	config, err := projectService.LoadConfig()
	if err != nil {
		return fmt.Errorf("加载项目配置失败: %v", err)
	}

	// Find the project
	var project *ProjectConfig
	for _, p := range config.Projects {
		if p.Name == buildHistory.ProjectName {
			project = &p
			break
		}
	}

	if project == nil {
		return fmt.Errorf("项目 '%s' 不存在", buildHistory.ProjectName)
	}

	// Get dependent services
	dependentServices := s.getDependentServices(config, buildHistory.ProjectName)

	// Reset build history record
	err = s.mongoDB.UpdateBuildHistory(ctx, buildID, map[string]interface{}{
		"status":     "pending",
		"start_time": time.Now(),
		"end_time":   nil,
		"duration":   0,
		"log":        "",
		"error":      "",
		"services":   dependentServices,
	})
	if err != nil {
		return fmt.Errorf("重置构建记录失败: %v", err)
	}

	// Build environment config from existing record
	// Need to fetch full environment details from database
	var envConfig *BuildEnvConfig
	if buildHistory.Environment != "" {
		envService := NewEnvironmentService(s.mongoDB)
		env, err := envService.GetEnvironment(buildHistory.Environment)
		if err == nil && env != nil {
			envConfig = &BuildEnvConfig{
				ID:        buildHistory.Environment,
				Name:      env.Name,
				MinioURL:  env.MinioURL,
				AccessKey: env.AccessKey,
				SecretKey: env.SecretKey,
				Bucket:    env.Bucket,
				Region:    env.Region,
			}
		} else {
			// Fallback to basic info if environment not found
			envConfig = &BuildEnvConfig{
				ID:   buildHistory.Environment,
				Name: buildHistory.EnvironmentName,
			}
		}
	}

	// Start the build process asynchronously
	go s.executeBuild(buildID, project, dependentServices, buildHistory.Server, buildHistory.Registry, envConfig)

	return nil
}

// GetBuildStatus returns the status of a specific build
// If this is the currently running build, return live log from memory buffer
func (s *BuildService) GetBuildStatus(buildID string) (*database.BuildHistory, error) {
	// 直接调用 GetBuildHistoryByID，它会处理实时日志
	return s.GetBuildHistoryByID(buildID)
}

// CancelBuild cancels a running build
func (s *BuildService) CancelBuild(buildID string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.UpdateBuildHistory(ctx, buildID, map[string]interface{}{
		"status":   "cancelled",
		"end_time": time.Now(),
		"log":      "构建已取消",
	})
}
func (s *BuildService) StartBuild(config map[string]interface{}) error {
	s.mu.Lock()
	if s.isRunning {
		s.mu.Unlock()
		return fmt.Errorf("构建已在进行中")
	}
	s.isRunning = true
	s.progress = 0
	s.status = "starting"
	s.currentStep = "初始化"
	s.logBuffer = make([]string, 0)
	s.config = config // Store config for TAG access
	s.mu.Unlock()

	go s.runBuild(config)
	return nil
}

// runBuild executes the build process
func (s *BuildService) runBuild(config map[string]interface{}) {
	defer func() {
		s.mu.Lock()
		s.isRunning = false
		s.mu.Unlock()
	}()

	// Change to project directory
	if err := s.changeDir(); err != nil {
		s.appendLog(fmt.Sprintf("❌ 切换目录失败: %v", err))
		s.mu.Lock()
		s.status = "failed"
		s.mu.Unlock()
		return
	}

	// Build all projects
	if err := s.buildAll(); err != nil {
		s.appendLog(fmt.Sprintf("❌ 构建项目失败: %v", err))
		s.mu.Lock()
		s.status = "failed"
		s.mu.Unlock()
		return
	}
	s.updateProgress(25, "构建完成")

	// Package all
	if err := s.packageAll(); err != nil {
		s.appendLog(fmt.Sprintf("❌ 打包失败: %v", err))
		s.mu.Lock()
		s.status = "failed"
		s.mu.Unlock()
		return
	}
	s.updateProgress(50, "打包完成")

	// Download releases
	if err := s.downloadReleases(); err != nil {
		s.appendLog(fmt.Sprintf("❌ 下载版本管理文件失败: %v", err))
		s.mu.Lock()
		s.status = "failed"
		s.mu.Unlock()
		return
	}
	s.updateProgress(75, "下载版本管理完成")

	// Update releases
	if err := s.updateReleases(); err != nil {
		s.appendLog(fmt.Sprintf("❌ 更新版本信息失败: %v", err))
		s.mu.Lock()
		s.status = "failed"
		s.mu.Unlock()
		return
	}
	s.updateProgress(100, "更新版本信息完成")

	s.mu.Lock()
	s.status = "completed"
	s.mu.Unlock()
	s.appendLog("🎉 构建和发布完成！")
}

// getTag returns the TAG value from config or default
func (s *BuildService) getTag() string {
	if tag, ok := s.config["tag"].(string); ok && tag != "" {
		return tag
	}
	return "latest" // Default tag
}

// changeDir changes to project directory
func (s *BuildService) changeDir() error {
	return nil // Already in correct directory
}

// GetStatus returns current build status
func (s *BuildService) GetStatus() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	return map[string]interface{}{
		"running":      s.isRunning,
		"progress":     s.progress,
		"status":       s.status,
		"current_step": s.currentStep,
		"timestamp":    time.Now().Unix(),
	}
}

// buildAll builds all projects
func (s *BuildService) buildAll() error {
	s.appendLog("🔧 开始构建所有项目...")

	cmd := exec.Command("make", "build-all")
	cmd.Dir = s.basePath
	cmd.Env = append(os.Environ(), "TAG="+s.getTag())

	output, err := cmd.CombinedOutput()
	s.appendLog(string(output))

	return err
}

// packageAll packages all artifacts
func (s *BuildService) packageAll() error {
	s.appendLog("📦 开始打包...")

	cmd := exec.Command("make", "package-all")
	cmd.Dir = s.basePath
	cmd.Env = append(os.Environ(), "TAG="+s.getTag())

	output, err := cmd.CombinedOutput()
	s.appendLog(string(output))

	return err
}

// uploadToMinIO uploads to MinIO
func (s *BuildService) uploadToMinIO() error {
	s.appendLog("🚀 开始上传到MinIO...")

	cmd := exec.Command("make", "upload-to-minio")
	cmd.Dir = s.basePath

	output, err := cmd.CombinedOutput()
	s.appendLog(string(output))

	return err
}

// downloadReleases downloads releases file
func (s *BuildService) downloadReleases() error {
	s.appendLog("🔄 下载版本管理文件...")

	cmd := exec.Command("make", "download-releases")
	cmd.Dir = s.basePath
	cmd.Env = append(os.Environ(), "TAG="+s.getTag())

	output, err := cmd.CombinedOutput()
	s.appendLog(string(output))

	return err
}

// updateReleases updates releases information
func (s *BuildService) updateReleases() error {
	s.appendLog("🔄 更新版本信息...")

	cmd := exec.Command("make", "update-releases")
	cmd.Dir = s.basePath
	cmd.Env = append(os.Environ(), "TAG="+s.getTag())

	output, err := cmd.CombinedOutput()
	s.appendLog(string(output))

	return err
}

// Cancel stops the build
func (s *BuildService) Cancel() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return fmt.Errorf("没有正在进行的构建")
	}

	s.status = "cancelled"
	return nil
}

// updateProgress updates progress
func (s *BuildService) updateProgress(progress int, step string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.progress = progress
	s.currentStep = step
}

// appendLog appends a log message
func (s *BuildService) appendLog(message string) {
	s.logMutex.Lock()
	defer s.logMutex.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logEntry := fmt.Sprintf("[%s] %s", timestamp, message)
	s.logBuffer = append(s.logBuffer, logEntry)
}

// GetLogs returns recent logs
func (s *BuildService) GetLogs(limit int) []string {
	s.logMutex.Lock()
	defer s.logMutex.Unlock()

	if limit <= 0 || limit > len(s.logBuffer) {
		return s.logBuffer
	}
	return s.logBuffer[len(s.logBuffer)-limit:]
}
