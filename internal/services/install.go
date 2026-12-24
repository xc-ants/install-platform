package services

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"install-platform/internal/database"
	"install-platform/internal/models"
)

// InstallService handles installation operations
type InstallService struct {
	basePath   string
	mongoDB    *database.MongoDB
	logFile    string
	isRunning  bool
	progress   int
	status     string
	mu         sync.Mutex
	logMutex   sync.Mutex
	logBuffer  []string
	cancelChan chan struct{}
	currentID  string
}

// NewInstallService creates a new install service
func NewInstallService(mongoDB *database.MongoDB) *InstallService {
	// logFile := filepath.Join(basePath, "install.log")
	return &InstallService{
		mongoDB: mongoDB,
		// logFile:   logFile,
		isRunning: false,
		progress:  0,
		status:    "ready",
		logBuffer: make([]string, 0),
	}
}

// InstallConfig represents installation configuration
type InstallConfig struct {
	ProjectID       string `json:"project_id"`
	ProjectName     string `json:"project_name"`
	ServerID        string `json:"server_id"`
	Version         string `json:"version"`
	InstallPath     string `json:"install_path"`
	InstallCmd      string `json:"install_cmd"`
	EnvironmentID   string `json:"environment_id"`
	EnvironmentName string `json:"environment_name"`
}

// InstallEnvConfig represents environment configuration for installation
type InstallEnvConfig struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MinioURL string `json:"minio_url"`
	Bucket   string `json:"bucket"`
}

// GetStatus returns current installation status
func (s *InstallService) GetStatus() map[string]interface{} {
	s.mu.Lock()
	defer s.mu.Unlock()

	return map[string]interface{}{
		"running":    s.isRunning,
		"progress":   s.progress,
		"status":     s.status,
		"install_id": s.currentID,
		"timestamp":  time.Now().Unix(),
	}
}

// StartInstall begins the remote installation process
func (s *InstallService) StartInstall(config *InstallConfig, server *models.Server) (*models.InstallHistory, error) {
	s.mu.Lock()
	if s.isRunning {
		s.mu.Unlock()
		return nil, fmt.Errorf("安装已在进行中")
	}
	s.isRunning = true
	s.progress = 0
	s.status = "starting"
	s.logBuffer = make([]string, 0)
	s.cancelChan = make(chan struct{})
	s.mu.Unlock()

	// Create install history record
	history := &models.InstallHistory{
		ProjectID:   config.ProjectID,
		ProjectName: config.ProjectName,
		ServerID:    config.ServerID,
		ServerName:  server.Name,
		ServerHost:  server.Host,
		Version:     config.Version,
		InstallPath: config.InstallPath,
		InstallCmd:  config.InstallCmd,
		Status:      "installing",
		Progress:    0,
		StartTime:   time.Now(),
	}

	// Insert into database
	ctx := context.Background()
	installID, err := s.mongoDB.InsertInstallHistory(ctx, history)
	if err != nil {
		s.mu.Lock()
		s.isRunning = false
		s.mu.Unlock()
		return nil, fmt.Errorf("创建安装记录失败: %v", err)
	}

	history.ID = installID
	s.currentID = installID

	// Start async installation
	go s.runRemoteInstall(history, server)

	return history, nil
}

// runRemoteInstall executes the remote installation via SSH
func (s *InstallService) runRemoteInstall(history *models.InstallHistory, server *models.Server) {
	ctx := context.Background()
	startTime := time.Now()
	var logBuilder strings.Builder

	defer func() {
		s.mu.Lock()
		s.isRunning = false
		s.mu.Unlock()
	}()

	// Log callback function
	logCallback := func(line string) {
		timestamp := time.Now().Format("15:04:05")
		logEntry := fmt.Sprintf("[%s] %s", timestamp, line)
		s.appendLog(logEntry)
		logBuilder.WriteString(line + "\n")
	}

	s.appendLog("═══════════════════════════════════════════════════════════════")
	s.appendLog(fmt.Sprintf("🚀 开始安装 %s 到 %s (%s)", history.ProjectName, history.ServerName, history.ServerHost))
	s.appendLog("═══════════════════════════════════════════════════════════════")
	logBuilder.WriteString(fmt.Sprintf("开始安装 %s 到 %s (%s)\n", history.ProjectName, history.ServerName, history.ServerHost))

	// Parse commands (support multiple lines)
	commands := strings.Split(history.InstallCmd, "\n")
	var validCommands []string
	for _, cmd := range commands {
		cmd = strings.TrimSpace(cmd)
		if cmd != "" && !strings.HasPrefix(cmd, "#") {
			validCommands = append(validCommands, cmd)
		}
	}

	totalSteps := len(validCommands)
	if totalSteps == 0 {
		s.appendLog("⚠️ 没有有效的安装命令")
		s.updateHistoryStatus(ctx, history.ID, "failed", logBuilder.String(), "没有有效的安装命令")
		s.mu.Lock()
		s.status = "failed"
		s.mu.Unlock()
		return
	}

	for i, cmd := range validCommands {
		// Check if cancelled
		select {
		case <-s.cancelChan:
			s.appendLog("⚠️ 安装已被取消")
			s.updateHistoryStatus(ctx, history.ID, "cancelled", logBuilder.String(), "用户取消")
			return
		default:
		}

		progress := int(float64(i+1) / float64(totalSteps) * 90) // Reserve 10% for completion
		s.updateProgress(progress)

		s.appendLog(fmt.Sprintf("📋 执行命令 [%d/%d]: %s", i+1, totalSteps, cmd))
		logBuilder.WriteString(fmt.Sprintf("执行命令 [%d/%d]: %s\n", i+1, totalSteps, cmd))

		// Execute command via SSH
		output, err := executeSSHCommandWithCallback(server, cmd, logCallback)
		if err != nil {
			s.appendLog(fmt.Sprintf("❌ 命令执行失败: %v", err))
			if output != "" {
				s.appendLog(fmt.Sprintf("输出: %s", output))
			}
			logBuilder.WriteString(fmt.Sprintf("错误: %v\n", err))
			s.updateHistoryStatus(ctx, history.ID, "failed", logBuilder.String(), err.Error())
			s.mu.Lock()
			s.status = "failed"
			s.mu.Unlock()
			return
		}

		s.appendLog(fmt.Sprintf("✅ 命令执行成功"))
		logBuilder.WriteString("命令执行成功\n")
	}

	// Calculate duration
	duration := int(time.Since(startTime).Seconds())

	// Update final status
	s.updateProgress(100)
	s.appendLog("═══════════════════════════════════════════════════════════════")
	s.appendLog(fmt.Sprintf("🎉 安装完成！耗时: %d 秒", duration))
	s.appendLog("═══════════════════════════════════════════════════════════════")
	logBuilder.WriteString(fmt.Sprintf("安装完成！耗时: %d 秒\n", duration))

	// Update database record
	endTime := time.Now()
	err := s.mongoDB.UpdateInstallHistory(ctx, history.ID, map[string]interface{}{
		"status":   "success",
		"progress": 100,
		"log":      logBuilder.String(),
		"end_time": endTime,
		"duration": duration,
	})
	if err != nil {
		s.appendLog(fmt.Sprintf("⚠️ 更新安装记录失败: %v", err))
	}

	s.mu.Lock()
	s.status = "completed"
	s.mu.Unlock()
}

// updateHistoryStatus updates install history status in database
func (s *InstallService) updateHistoryStatus(ctx context.Context, id, status, log, errMsg string) {
	endTime := time.Now()
	update := map[string]interface{}{
		"status":   status,
		"log":      log,
		"end_time": endTime,
	}
	if errMsg != "" {
		update["error"] = errMsg
	}
	s.mongoDB.UpdateInstallHistory(ctx, id, update)
}

// Cancel stops the installation
func (s *InstallService) Cancel() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if !s.isRunning {
		return fmt.Errorf("没有正在进行的安装")
	}

	if s.cancelChan != nil {
		close(s.cancelChan)
	}
	s.status = "cancelled"
	return nil
}

// CancelInstall cancels installation by ID
func (s *InstallService) CancelInstall(installID string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.currentID != installID {
		return fmt.Errorf("安装ID不匹配")
	}

	if !s.isRunning {
		return fmt.Errorf("该安装任务已停止")
	}

	if s.cancelChan != nil {
		close(s.cancelChan)
	}
	s.status = "cancelled"

	// Update database
	ctx := context.Background()
	s.mongoDB.UpdateInstallHistory(ctx, installID, map[string]interface{}{
		"status":   "cancelled",
		"end_time": time.Now(),
		"error":    "用户取消",
	})

	return nil
}

// updateProgress updates progress
func (s *InstallService) updateProgress(progress int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.progress = progress

	// Also update in database
	if s.currentID != "" && s.mongoDB != nil {
		ctx := context.Background()
		s.mongoDB.UpdateInstallHistory(ctx, s.currentID, map[string]interface{}{
			"progress": progress,
		})
	}
}

// appendLog appends a log message
func (s *InstallService) appendLog(message string) {
	s.logMutex.Lock()
	defer s.logMutex.Unlock()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	logEntry := fmt.Sprintf("[%s] %s", timestamp, message)
	s.logBuffer = append(s.logBuffer, logEntry)

	// Also write to log file
	file, err := os.OpenFile(s.logFile, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err == nil {
		defer file.Close()
		fmt.Fprintln(file, logEntry)
	}
}

// GetLogs returns recent logs
func (s *InstallService) GetLogs(limit int) []string {
	s.logMutex.Lock()
	defer s.logMutex.Unlock()

	if limit <= 0 || limit > len(s.logBuffer) {
		return s.logBuffer
	}
	return s.logBuffer[len(s.logBuffer)-limit:]
}

// GetConfig loads configuration
func (s *InstallService) GetConfig() map[string]interface{} {
	confPath := filepath.Join(s.basePath, "install.conf")
	config := make(map[string]interface{})

	content, err := os.ReadFile(confPath)
	if err != nil {
		return config
	}

	scanner := bufio.NewScanner(strings.NewReader(string(content)))
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		parts := strings.SplitN(line, "=", 2)
		if len(parts) == 2 {
			config[parts[0]] = parts[1]
		}
	}

	return config
}

// SaveConfig saves configuration
func (s *InstallService) SaveConfig(config map[string]interface{}) error {
	confPath := filepath.Join(s.basePath, "install.conf")

	var confContent string
	for key, value := range config {
		confContent += fmt.Sprintf("%s=%v\n", key, value)
	}

	return os.WriteFile(confPath, []byte(confContent), 0644)
}

// GetSystemInfo returns system information
func (s *InstallService) GetSystemInfo() map[string]interface{} {
	info := make(map[string]interface{})

	info["base_path"] = s.basePath
	info["timestamp"] = time.Now().Unix()

	// Docker 状态检查
	dockerStatus := "unknown"
	if checkDockerStatus() {
		dockerStatus = "running"
	} else {
		dockerStatus = "stopped"
	}
	info["docker_status"] = dockerStatus

	// 磁盘信息
	diskInfo := getDiskInfo()
	info["disk_info"] = diskInfo

	// Go 版本
	info["go_version"] = getGoVersion()

	// 平台版本
	info["platform_version"] = "v1.0.0"

	return info
}

// checkDockerStatus 检查 Docker 是否运行
func checkDockerStatus() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "docker", "info")
	err := cmd.Run()
	return err == nil
}

// getDiskInfo 获取磁盘信息
func getDiskInfo() string {
	// 尝试获取根目录磁盘使用情况
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var cmd *exec.Cmd
	// 根据操作系统选择命令
	if isWindows() {
		cmd = exec.CommandContext(ctx, "wmic", "logicaldisk", "get", "size,freespace,caption")
	} else {
		cmd = exec.CommandContext(ctx, "df", "-h", "/")
	}

	output, err := cmd.Output()
	if err != nil {
		return "获取失败"
	}

	// 解析输出，简化显示
	lines := strings.Split(string(output), "\n")
	if len(lines) >= 2 {
		// 返回简化的磁盘信息
		return strings.TrimSpace(lines[1])
	}

	return string(output)
}

// getGoVersion 获取 Go 版本
func getGoVersion() string {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "go", "version")
	output, err := cmd.Output()
	if err != nil {
		return "未安装"
	}

	// 解析 "go version go1.21.0 linux/amd64"
	parts := strings.Fields(string(output))
	if len(parts) >= 3 {
		return parts[2]
	}
	return strings.TrimSpace(string(output))
}

// isWindows 检查是否为 Windows 系统
func isWindows() bool {
	return strings.Contains(strings.ToLower(os.Getenv("OS")), "windows")
}

// GetInstallHistory returns installation history from database
func (s *InstallService) GetInstallHistory(limit int64) ([]models.InstallHistory, error) {
	ctx := context.Background()
	return s.mongoDB.FindInstallHistories(ctx, limit)
}

// GetInstallHistoryByID returns a specific installation history
func (s *InstallService) GetInstallHistoryByID(id string) (*models.InstallHistory, error) {
	ctx := context.Background()
	return s.mongoDB.FindInstallHistoryByID(ctx, id)
}

// GetInstallHistoryByProject returns installation history for a specific project
func (s *InstallService) GetInstallHistoryByProject(projectID string) ([]models.InstallHistory, error) {
	ctx := context.Background()
	return s.mongoDB.FindInstallHistoriesByProject(ctx, projectID)
}

// GetInstallHistoryByServer returns installation history for a specific server
func (s *InstallService) GetInstallHistoryByServer(serverID string) ([]models.InstallHistory, error) {
	ctx := context.Background()
	return s.mongoDB.FindInstallHistoriesByServer(ctx, serverID)
}

// DeleteInstallHistory deletes an installation history record
func (s *InstallService) DeleteInstallHistory(id string) error {
	ctx := context.Background()
	return s.mongoDB.DeleteInstallHistory(ctx, id)
}

// GetInstallStatus returns the status of a specific installation
func (s *InstallService) GetInstallStatus(installID string) (*models.InstallHistory, error) {
	// First check if it's the current running install
	s.mu.Lock()
	if s.currentID == installID && s.isRunning {
		// Return live data
		s.mu.Unlock()
		ctx := context.Background()
		history, err := s.mongoDB.FindInstallHistoryByID(ctx, installID)
		if err != nil {
			return nil, err
		}
		// Update with live log
		s.logMutex.Lock()
		history.Log = strings.Join(s.logBuffer, "\n")
		history.Progress = s.progress
		s.logMutex.Unlock()
		return history, nil
	}
	s.mu.Unlock()

	// Otherwise fetch from database
	ctx := context.Background()
	return s.mongoDB.FindInstallHistoryByID(ctx, installID)
}

// GenerateInstallCommand generates install command based on project configuration
func (s *InstallService) GenerateInstallCommand(project *models.Project, version string, server *models.Server, envConfig *InstallEnvConfig) string {
	// Default install command template
	installPath := fmt.Sprintf("%s", project.Name)

	// 获取 MinIO URL 和 Bucket
	minioURL := "http://alpha-oss.rongma.tech:9000"
	bucket := project.Bucket
	if envConfig != nil {
		if envConfig.MinioURL != "" {
			minioURL = envConfig.MinioURL
		}
		if envConfig.Bucket != "" {
			bucket = envConfig.Bucket
		}
	}

	var commands []string
	versionArg := ""
	if strings.TrimSpace(version) != "" {
		versionArg = fmt.Sprintf(" -version %s", strings.TrimSpace(version))
	}

	switch project.Name {
	case "ztna-package":
		// ZTNA 项目专用安装命令
		commands = []string{
			fmt.Sprintf("# 安装 ZTNA Connector %s 到 %s", version, server.Host),
			fmt.Sprintf("# 环境: %s", getEnvName(envConfig)),
			// fmt.Sprintf("# MinIO: %s, Bucket: %s", minioURL, bucket),
			"# 下载安装包",
			"# -c 参数替换为自己的",
			fmt.Sprintf("curl -sL https://%s/ztna-connector -o /tmp/install-agent.sh && chmod +x /tmp/install-agent.sh && /tmp/install-agent.sh -c Vmv6DPeT8jlD8u0wG7Y0hFv4LGnH2EWSRXZ186aI3L4Rd+jDCDSE0UoFdq+ZdDw+KSOucWx8ZfFcrY0sexpwC8stT7tPmcXAhbos9y4ZVQ==", minioURL),
		}
	case "edr-local-package":
		// EDR Local 项目安装命令
		commands = []string{
			fmt.Sprintf("# 安装 EDR Local %s 到 %s", version, server.Host),
			fmt.Sprintf("# 环境: %s", getEnvName(envConfig)),
			// fmt.Sprintf("# MinIO: %s, Bucket: %s", minioURL, bucket),
			"# 下载安装包",
			"# -org_name,-org_secret 参数替换为自己的，若指定版本会自动追加 -version 参数",
			fmt.Sprintf("curl -sSL %s/%s/install-agent.sh | bash -s -- -org_name d69d209b5f2621a6 -org_secret cd6b0fd958c609cc47528cba73150a67%s", minioURL, bucket, versionArg),
		}
	case "sase-local-package":
		// SASE Local 项目安装命令
		commands = []string{
			fmt.Sprintf("# 安装 SASE Local %s 到 %s", version, server.Host),
			fmt.Sprintf("# 环境: %s", getEnvName(envConfig)),
			// fmt.Sprintf("# MinIO: %s, Bucket: %s", minioURL, bucket),
			"# 下载安装包",
			"# -org_name,-org_secret 参数替换为自己的，若指定版本会自动追加 -version 参数",
			fmt.Sprintf("curl -sSL %s/%s/install-agent.sh | bash -s -- -org_name d69d209b5f2621a6 -org_secret cd6b0fd958c609cc47528cba73150a67%s", minioURL, bucket, versionArg),
		}
	case "sase-ts-package":
		// SASE TS 项目安装命令
		commands = []string{
			fmt.Sprintf("# 安装 SASE TS %s 到 %s", version, server.Host),
			fmt.Sprintf("# 环境: %s", getEnvName(envConfig)),
			// fmt.Sprintf("# MinIO: %s, Bucket: %s", minioURL, bucket),
			"# 下载安装包",
			"# -org_name,-org_secret 参数替换为自己的，若指定版本会自动追加 -version 参数",
			fmt.Sprintf("curl -sSL %s/%s/install-agent.sh | bash -s -- -org_name d69d209b5f2621a6 -org_secret cd6b0fd958c609cc47528cba73150a67%s", minioURL, bucket, versionArg),
		}
	default:
		// 默认安装命令模板
		commands = []string{
			fmt.Sprintf("# 安装 %s %s 到 %s", project.Name, version, server.Host),
			fmt.Sprintf("# 环境: %s", getEnvName(envConfig)),
			fmt.Sprintf("# MinIO: %s, Bucket: %s", minioURL, bucket),
			fmt.Sprintf("mkdir -p %s", installPath),
			fmt.Sprintf("cd %s", installPath),
			"# 以下是示例命令，请根据实际情况修改",
			fmt.Sprintf("wget -O install.tar.gz \"%s/%s/%s/%s_linux_amd64.tar.gz\"", minioURL, bucket, version, project.Name),
			"tar -xzf install.tar.gz",
			"chmod +x install.sh",
			"./install.sh",
		}
	}

	return strings.Join(commands, "\n")
}

// getEnvName returns environment name or default
func getEnvName(envConfig *InstallEnvConfig) string {
	if envConfig != nil && envConfig.Name != "" {
		return envConfig.Name
	}
	return "默认环境"
}
