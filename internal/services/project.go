package services

import (
	"bufio"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"

	// "path/filepath"
	"strings"

	"install-platform/internal/database"
	"install-platform/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"gopkg.in/yaml.v3"
)

// ProjectConfig represents a project configuration
type ProjectConfig struct {
	Name        string          `yaml:"name" json:"name"`
	Description string          `yaml:"description,omitempty" json:"description,omitempty"`
	Repo        string          `yaml:"repo" json:"repo"`
	Tag         string          `yaml:"tag" json:"tag"`
	ClonePath   string          `yaml:"clone_path" json:"clone_path"`
	Server      string          `yaml:"server" json:"server"` // 构建服务器ID或名称
	Bucket      string          `yaml:"bucket" json:"bucket"` // MinIO Bucket 名称
	Services    []ServiceConfig `yaml:"services" json:"services"`
}

// ServiceConfig represents a service within a project (for YAML config)
type ServiceConfig struct {
	Name       string `yaml:"name" json:"name"`
	Repo       string `yaml:"repo" json:"repo"`
	Tag        string `yaml:"tag" json:"tag"`
	BuildDir   string `yaml:"build_dir" json:"build_dir"`
	Dockerfile string `yaml:"dockerfile" json:"dockerfile"`
	Image      string `yaml:"image" json:"image"`
	Output     string `yaml:"output" json:"output"`
	BuildCmd   string `yaml:"build_cmd" json:"build_cmd"`
}

// ProjectsConfig represents the entire projects configuration
type ProjectsConfig struct {
	Projects []ProjectConfig `yaml:"projects" json:"projects"`
}

// ProjectService handles project configuration operations
type ProjectService struct {
	mongoDB *database.MongoDB
}

// NewProjectService creates a new project service
func NewProjectService(mongoDB *database.MongoDB) *ProjectService {
	return &ProjectService{
		mongoDB: mongoDB,
	}
}

// LoadProjectsFromYAML loads projects configuration from projects.yaml file
func (s *ProjectService) LoadProjectsFromYAML() (*ProjectsConfig, error) {
	// Try to load from projects.yaml in the current directory
	configPath := "projects.yaml"
	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		// Try in the parent directory
		configPath = "../projects.yaml"
		if _, err := os.Stat(configPath); os.IsNotExist(err) {
			return &ProjectsConfig{Projects: []ProjectConfig{}}, nil
		}
	}

	data, err := os.ReadFile(configPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read projects.yaml: %v", err)
	}

	var config ProjectsConfig
	if err := yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse projects.yaml: %v", err)
	}

	return &config, nil
}

// LoadConfig loads the projects configuration
func (s *ProjectService) LoadConfig() (*ProjectsConfig, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	projects, err := s.mongoDB.FindProjects(ctx)
	if err != nil {
		return nil, err
	}

	// Convert database.Project to services.ProjectConfig
	// Note: Database Project only stores basic info, other fields come from YAML
	var projectConfigs []ProjectConfig
	for _, p := range projects {
		projectConfigs = append(projectConfigs, ProjectConfig{
			Name:        p.Name,
			Description: p.Description,
			Repo:        p.Repo,
			Tag:         p.Tag,
			ClonePath:   p.ClonePath,
			Bucket:      p.Bucket,
			Server:      p.Server,
			// Other fields (BuildDir, Dockerfile, etc.) should come from remote YAML
		})
	}

	return &ProjectsConfig{Projects: projectConfigs}, nil
}

// GetProjectByName gets a project by name from the database
func (s *ProjectService) GetProjectByName(name string) (*models.Project, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	return s.mongoDB.FindProjectByName(ctx, name)
}

// SaveConfig saves the projects configuration
func (s *ProjectService) SaveConfig(config *ProjectsConfig) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Delete all existing projects
	if err := s.mongoDB.DeleteAllProjects(ctx); err != nil {
		return err
	}

	// Insert all projects (only basic info to database)
	for _, p := range config.Projects {
		project := &database.Project{
			Name:        p.Name,
			Description: p.Description,
			Repo:        p.Repo,
			Tag:         p.Tag,
			ClonePath:   p.ClonePath,
			Server:      p.Server,
		}
		if err := s.mongoDB.InsertProject(ctx, project); err != nil {
			return err
		}
	}

	return nil
}

// GetGitInfo gets tags and branches from a Git repository
func (s *ProjectService) GetGitInfo(repoURL string) (map[string]interface{}, error) {
	// Create a temporary directory for git operations
	tempDir, err := os.MkdirTemp("", "git-info-*")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	// Clone the repository (shallow clone for speed)
	cmd := exec.Command("git", "clone", "--depth", "1", repoURL, tempDir)
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("failed to clone repo: %s", string(output))
	}

	// Change to the cloned directory
	oldDir, _ := os.Getwd()
	os.Chdir(tempDir)
	defer os.Chdir(oldDir)

	// Get all tags
	tagsCmd := exec.Command("git", "tag", "-l")
	tagsOutput, err := tagsCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get tags: %v", err)
	}

	// Get all branches
	branchesCmd := exec.Command("git", "branch", "-r")
	branchesOutput, err := branchesCmd.Output()
	if err != nil {
		return nil, fmt.Errorf("failed to get branches: %v", err)
	}

	// Parse tags
	tags := strings.Split(strings.TrimSpace(string(tagsOutput)), "\n")
	if len(tags) == 1 && tags[0] == "" {
		tags = []string{}
	}

	// Parse branches (remove 'origin/' prefix and filter out HEAD)
	branchesRaw := strings.Split(strings.TrimSpace(string(branchesOutput)), "\n")
	var branches []string
	for _, branch := range branchesRaw {
		branch = strings.TrimSpace(branch)
		if strings.HasPrefix(branch, "origin/") && !strings.Contains(branch, "HEAD") {
			branches = append(branches, strings.TrimPrefix(branch, "origin/"))
		}
	}

	return map[string]interface{}{
		"tags":     tags,
		"branches": branches,
	}, nil
}

// GetGitInfoFromAPI gets git info using GitHub/GitLab API (fallback method)
func (s *ProjectService) GetGitInfoFromAPI(repoURL string) (map[string]interface{}, error) {
	// Parse repository URL to extract owner/repo
	// This is a simplified implementation - you might need to handle different Git hosting services
	if strings.Contains(repoURL, "github.com") {
		return s.getGitHubInfo(repoURL)
	} else if strings.Contains(repoURL, "gitlab") {
		return s.getGitLabInfo(repoURL)
	}

	return nil, fmt.Errorf("unsupported Git hosting service")
}

func (s *ProjectService) getGitHubInfo(repoURL string) (map[string]interface{}, error) {
	// Extract owner/repo from GitHub URL
	parts := strings.Split(repoURL, "github.com/")
	if len(parts) < 2 {
		return nil, fmt.Errorf("invalid GitHub URL")
	}

	repoPath := strings.TrimSuffix(parts[1], ".git")
	apiURL := fmt.Sprintf("https://api.github.com/repos/%s/tags", repoPath)

	resp, err := http.Get(apiURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var tagsData []map[string]interface{}
	if err := json.Unmarshal(body, &tagsData); err != nil {
		return nil, err
	}

	var tags []string
	for _, tag := range tagsData {
		if name, ok := tag["name"].(string); ok {
			tags = append(tags, name)
		}
	}

	// Get branches
	branchesURL := fmt.Sprintf("https://api.github.com/repos/%s/branches", repoPath)
	resp, err = http.Get(branchesURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var branchesData []map[string]interface{}
	if err := json.Unmarshal(body, &branchesData); err != nil {
		return nil, err
	}

	var branches []string
	for _, branch := range branchesData {
		if name, ok := branch["name"].(string); ok {
			branches = append(branches, name)
		}
	}

	return map[string]interface{}{
		"tags":     tags,
		"branches": branches,
	}, nil
}

func (s *ProjectService) getGitLabInfo(repoURL string) (map[string]interface{}, error) {
	// Simplified GitLab API implementation
	// You might need to adjust based on your GitLab instance
	return map[string]interface{}{
		"tags":     []string{},
		"branches": []string{},
	}, fmt.Errorf("GitLab API not fully implemented")
}

// ValidateProject validates a project configuration
func (s *ProjectService) ValidateProject(project *ProjectConfig) error {
	if project.Name == "" {
		return fmt.Errorf("project name is required")
	}
	if project.Repo == "" {
		return fmt.Errorf("repository URL is required")
	}
	if project.Bucket == "" {
		project.Bucket = "local-edr"
	}
	return nil
}

// ValidateService validates a service configuration
func (s *ProjectService) ValidateService(service *ServiceConfig) error {
	if service.Name == "" {
		return fmt.Errorf("service name is required")
	}
	if service.Repo == "" {
		return fmt.Errorf("service repo is required")
	}
	if service.Tag == "" {
		service.Tag = "main"
	}
	if service.BuildDir == "" {
		service.BuildDir = "."
	}
	if service.Dockerfile == "" {
		service.Dockerfile = "Dockerfile"
	}
	return nil
}

// AddProject adds a new project to the configuration
func (s *ProjectService) AddProject(project *ProjectConfig) error {
	if err := s.ValidateProject(project); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Check if project already exists
	existing, err := s.mongoDB.FindProjectByName(ctx, project.Name)
	if err == nil && existing != nil {
		return fmt.Errorf("project with name '%s' already exists", project.Name)
	}

	// Convert to database.Project (only basic info)
	dbProject := &database.Project{
		Name:        project.Name,
		Description: project.Description,
		Repo:        project.Repo,
		Tag:         project.Tag,
		ClonePath:   project.ClonePath,
		Bucket:      project.Bucket,
		Server:      project.Server,
	}

	if err := s.mongoDB.InsertProject(ctx, dbProject); err != nil {
		return err
	}

	return nil
}

// UpdateProject updates an existing project
func (s *ProjectService) UpdateProject(name string, project *ProjectConfig) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Find the project by name
	existing, err := s.mongoDB.FindProjectByName(ctx, name)
	if err != nil {
		return fmt.Errorf("project '%s' not found", name)
	}

	// Build update map with only non-empty fields (partial update)
	update := bson.M{}

	if project.Name != "" {
		update["name"] = project.Name
	}
	if project.Description != "" {
		update["description"] = project.Description
	}
	if project.Repo != "" {
		update["repo"] = project.Repo
	}
	if project.Tag != "" {
		update["tag"] = project.Tag
	}
	if project.ClonePath != "" {
		update["clone_path"] = project.ClonePath
	}
	if project.Bucket != "" {
		update["bucket"] = project.Bucket
	}
	// Server field - always update if provided (even empty string to clear it)
	if project.Server != "" {
		update["server"] = project.Server
	}
	if project.Services != nil {
		update["services"] = project.Services
	}

	if len(update) == 0 {
		return fmt.Errorf("no fields to update")
	}

	return s.mongoDB.UpdateProject(ctx, existing.ID, update)
}

// DeleteProject deletes a project from the configuration
func (s *ProjectService) DeleteProject(name string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Find the project by name
	existing, err := s.mongoDB.FindProjectByName(ctx, name)
	if err != nil {
		return fmt.Errorf("project '%s' not found", name)
	}

	return s.mongoDB.DeleteProject(ctx, existing.ID)
}

// CloneRepository clones the project repository to the specified path
func (s *ProjectService) CloneRepository(project *ProjectConfig) error {
	clonePath := project.ClonePath
	if clonePath == "" {
		// Use default base path if not specified
		clonePath = "/opt/projects/" + project.Name
	}

	// Create directory if it doesn't exist
	if err := os.MkdirAll(clonePath, 0755); err != nil {
		return fmt.Errorf("failed to create directory %s: %v", clonePath, err)
	}

	// Check if directory is empty
	entries, err := os.ReadDir(clonePath)
	if err != nil {
		return fmt.Errorf("failed to read directory %s: %v", clonePath, err)
	}

	if len(entries) > 0 {
		return fmt.Errorf("directory %s is not empty", clonePath)
	}

	// Execute git clone
	cmd := exec.Command("git", "clone", project.Repo, clonePath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("git clone failed: %v, output: %s", err, string(output))
	}

	// If tag is specified and not "main" or "master", checkout to that tag/branch
	if project.Tag != "" && project.Tag != "main" && project.Tag != "master" {
		cmd = exec.Command("git", "checkout", project.Tag)
		cmd.Dir = clonePath
		if output, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("git checkout failed: %v, output: %s", err, string(output))
		}
	}

	fmt.Printf("Successfully cloned repository %s to %s\n", project.Repo, clonePath)
	return nil
}

// AddServiceToProject adds a service to a specific project
func (s *ProjectService) AddServiceToProject(projectName string, service *ServiceConfig) error {
	config, err := s.LoadConfig()
	if err != nil {
		return err
	}

	// Find the project
	var project *ProjectConfig
	for i := range config.Projects {
		if config.Projects[i].Name == projectName {
			project = &config.Projects[i]
			break
		}
	}

	if project == nil {
		return fmt.Errorf("project %s not found", projectName)
	}

	// Validate service
	if err := s.ValidateService(service); err != nil {
		return err
	}

	// Add service to project
	project.Services = append(project.Services, *service)

	// Save configuration
	return s.SaveConfig(config)
}

// UpdateProjectCodeOnServer updates project code on remote server
func (s *ProjectService) UpdateProjectCodeOnServer(projectName string, serverID string, serverService *ServerService) (string, error) {
	var output strings.Builder
	err := s.UpdateProjectCodeOnServerWithCallback(projectName, serverID, serverService, func(line string) {
		output.WriteString(line + "\n")
	})
	return output.String(), err
}

// UpdateProjectCodeOnServerWithCallback updates project code on remote server with real-time callback
func (s *ProjectService) UpdateProjectCodeOnServerWithCallback(projectName string, serverID string, serverService *ServerService, logCallback func(string)) error {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	log := func(msg string) {
		if logCallback != nil {
			logCallback(msg)
		}
	}

	log("=== 开始更新代码 ===")
	log("")

	// Get project information
	log("1️⃣ 获取项目信息...")
	project, err := s.mongoDB.FindProjectByName(ctx, projectName)
	if err != nil {
		log(fmt.Sprintf("   ✗ 项目未找到: %v", err))
		return fmt.Errorf("project not found: %v", err)
	}
	log(fmt.Sprintf("   ✓ 项目: %s", project.Name))
	log(fmt.Sprintf("   ✓ 仓库: %s", project.Repo))
	log(fmt.Sprintf("   ✓ 分支/标签: %s", project.Tag))
	log("")

	// 优先使用传入的服务器ID
	targetServerID := serverID

	// Check if server is configured
	if targetServerID == "" {
		log("   ✗ 请先选择构建服务器")
		return fmt.Errorf("please select a build server")
	}

	// Get server information
	log("2️⃣ 获取构建服务器信息...")
	servers, err := serverService.GetServers()
	if err != nil {
		log(fmt.Sprintf("   ✗ 获取服务器失败: %v", err))
		return fmt.Errorf("failed to get servers: %v", err)
	}

	var server *models.Server
	for i := range servers {
		if servers[i].ID.Hex() == targetServerID || servers[i].Name == targetServerID {
			server = &servers[i]
			break
		}
	}

	if server == nil {
		log(fmt.Sprintf("   ✗ 服务器 '%s' 未找到", targetServerID))
		return fmt.Errorf("server '%s' not found", targetServerID)
	}
	log(fmt.Sprintf("   ✓ 服务器: %s (%s@%s:%d)", server.Name, server.User, server.Host, server.Port))
	log("")

	// Determine project path on remote server
	projectPath := project.ClonePath
	if projectPath == "" {
		projectPath = fmt.Sprintf("/opt/projects/%s", project.Name)
	}
	log(fmt.Sprintf("   ✓ 目标路径: %s", projectPath))
	log("")

	// Test SSH connection
	log("3️⃣ 测试 SSH 连接...")
	testCmd := "echo 'SSH connection successful'"
	testResult, err := executeSSHCommand(server, testCmd)
	if err != nil {
		log(fmt.Sprintf("   ✗ SSH 连接失败: %v", err))
		return fmt.Errorf("SSH connection failed: %v", err)
	}
	log(fmt.Sprintf("   ✓ %s", strings.TrimSpace(testResult)))
	log("")

	// Check if directory exists
	log("4️⃣ 检查项目目录...")
	checkCmd := fmt.Sprintf("test -d %s && echo 'exists' || echo 'not_exists'", projectPath)
	checkResult, err := executeSSHCommand(server, checkCmd)
	if err != nil {
		log(fmt.Sprintf("   ✗ 检查目录失败: %v", err))
		return fmt.Errorf("failed to check directory: %v", err)
	}

	if strings.TrimSpace(checkResult) == "not_exists" {
		log("   ⚠ 目录不存在，准备创建并克隆仓库")
		log("")

		// Create directory
		log("5️⃣ 创建项目目录...")
		mkdirCmd := fmt.Sprintf("sudo mkdir -p %s && sudo chown -R $USER:$USER %s", projectPath, projectPath)
		mkdirOutput, err := executeSSHCommand(server, mkdirCmd)
		if err != nil {
			log(fmt.Sprintf("   ✗ 创建目录失败: %v", err))
			log(fmt.Sprintf("   输出: %s", mkdirOutput))
			return fmt.Errorf("failed to create directory: %v", err)
		}
		log(fmt.Sprintf("   ✓ 目录创建成功: %s", projectPath))
		log("")

		// Clone repository
		log("6️⃣ 克隆代码仓库...")
		cloneCmd := fmt.Sprintf("git clone %s %s", project.Repo, projectPath)
		cloneOutput, err := executeSSHCommand(server, cloneCmd)
		if err != nil {
			log(fmt.Sprintf("   ✗ 克隆失败: %v", err))
			log(fmt.Sprintf("   输出: %s", cloneOutput))
			return fmt.Errorf("failed to clone repository: %v", err)
		}
		log("   ✓ 克隆成功")
		if cloneOutput != "" {
			log(fmt.Sprintf("   输出: %s", strings.TrimSpace(cloneOutput)))
		}
		log("")

		// Checkout to specific tag/branch
		if project.Tag != "" && project.Tag != "main" && project.Tag != "master" {
			log(fmt.Sprintf("7️⃣ 切换到分支/标签: %s...", project.Tag))
			checkoutCmd := fmt.Sprintf("cd %s && git checkout %s", projectPath, project.Tag)
			checkoutOutput, err := executeSSHCommand(server, checkoutCmd)
			if err != nil {
				log(fmt.Sprintf("   ✗ 切换失败: %v", err))
				return fmt.Errorf("failed to checkout: %v", err)
			}
			log("   ✓ 切换成功")
			if checkoutOutput != "" {
				log(fmt.Sprintf("   输出: %s", strings.TrimSpace(checkoutOutput)))
			}
			log("")
		}
	} else {
		log("   ✓ 目录已存在")
		log("")

		// Check working tree status before pull
		log("5️⃣ 检查本地工作区状态...")
		statusCmd := fmt.Sprintf("cd %s && git status --porcelain", projectPath)
		statusOutput, statusErr := executeSSHCommand(server, statusCmd)
		if statusErr != nil {
			log(fmt.Sprintf("   ⚠ 工作区状态检查失败: %v", statusErr))
		} else if strings.TrimSpace(statusOutput) != "" {
			log("   ⚠ 检测到本地未提交修改，直接拉取代码可能失败")
			for _, line := range strings.Split(strings.TrimSpace(statusOutput), "\n") {
				if strings.TrimSpace(line) != "" {
					log(fmt.Sprintf("   • %s", strings.TrimSpace(line)))
				}
			}
		} else {
			log("   ✓ 工作区干净")
		}
		log("")

		// Get current branch
		log("6️⃣ 检查当前分支...")
		branchCmd := fmt.Sprintf("cd %s && git rev-parse --abbrev-ref HEAD", projectPath)
		currentBranch, err := executeSSHCommand(server, branchCmd)
		if err != nil {
			log(fmt.Sprintf("   ✗ 检查分支失败: %v", err))
		} else {
			currentBranch = strings.TrimSpace(currentBranch)
			log(fmt.Sprintf("   ✓ 当前分支: %s", currentBranch))
		}
		log("")

		// Pull latest code
		log("7️⃣ 拉取最新代码...")

		// Try to pull with specified tag first, if fails, use current branch
		var pullCmd string
		targetBranch := project.Tag
		if targetBranch == "" {
			targetBranch = currentBranch
		}

		// First fetch all
		fetchCmd := fmt.Sprintf("cd %s && git fetch --all", projectPath)
		fetchOutput, err := executeSSHCommand(server, fetchCmd)
		if err != nil {
			log(fmt.Sprintf("   ✗ Fetch 失败: %v", err))
			log(fmt.Sprintf("   输出: %s", fetchOutput))
		} else {
			log("   ✓ Fetch 完成")
		}

		// Check if target branch exists remotely
		checkBranchCmd := fmt.Sprintf("cd %s && git ls-remote --heads origin %s", projectPath, targetBranch)
		checkOutput, err := executeSSHCommand(server, checkBranchCmd)

		if err == nil && strings.TrimSpace(checkOutput) != "" {
			// Branch exists, pull it
			pullCmd = fmt.Sprintf("cd %s && git pull origin %s", projectPath, targetBranch)
		} else {
			// Branch doesn't exist, just pull current branch
			log(fmt.Sprintf("   ⚠ 远程分支 '%s' 不存在，使用当前分支拉取", targetBranch))
			pullCmd = fmt.Sprintf("cd %s && git pull", projectPath)
		}

		pullOutput, err := executeSSHCommand(server, pullCmd)
		if err != nil {
			if strings.Contains(pullOutput, "本地修改将被合并操作覆盖") || strings.Contains(pullOutput, "would be overwritten by merge") {
				log("   ⚠ Git 拉取被阻止：检测到本地文件修改会被覆盖")
				log("   💡 建议处理方式：")
				log("   1. 先提交本地修改")
				log("   2. 或执行 git stash 暂存本地修改")
				log("   3. 确认 install.conf 等文件是否属于本地定制文件")
			}
			log(fmt.Sprintf("   ✗ 拉取失败: %v", err))
			log(fmt.Sprintf("   输出: %s", pullOutput))
			return fmt.Errorf("failed to pull code: %v", err)
		}
		log("   ✓ 拉取成功")
		if pullOutput != "" {
			log(fmt.Sprintf("   输出: %s", strings.TrimSpace(pullOutput)))
		}
		log("")
	}

	// Verify the code was actually cloned/pulled
	log("🔍 验证代码目录...")
	verifyCmd := fmt.Sprintf("ls -la %s && echo '---' && cd %s && git rev-parse --abbrev-ref HEAD && git log -1 --oneline", projectPath, projectPath)
	verifyOutput, err := executeSSHCommand(server, verifyCmd)
	if err != nil {
		log(fmt.Sprintf("   ⚠ 验证失败: %v", err))
		log(fmt.Sprintf("   输出: %s", verifyOutput))
		// Don't return error, just warn
	} else {
		log("   ✓ 目录内容验证成功")
		log(fmt.Sprintf("   详情:\n%s", verifyOutput))
	}

	log("")
	log("=== ✅ 代码更新完成 ===")
	return nil
}

// executeSSHCommand executes a command on remote server via SSH
func executeSSHCommand(server *models.Server, command string) (string, error) {
	return executeSSHCommandWithCallback(server, command, nil)
}

// LogCallback is a function type for real-time log updates
type LogCallback func(line string)

// executeSSHCommandWithCallback executes a command on remote server via SSH with real-time log callback
func executeSSHCommandWithCallback(server *models.Server, command string, callback LogCallback) (string, error) {
	var cmd *exec.Cmd
	forceTTY := callback != nil

	// Wrap command to load and export user's environment variables
	// Use stdbuf with bash -c to force line-buffered output for real-time logging
	wrappedCommand := fmt.Sprintf(`source /etc/profile 2>/dev/null; source ~/.profile 2>/dev/null; source ~/.bashrc 2>/dev/null; export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin:/usr/local/bin"; export GOPATH="$HOME/go"; stdbuf -oL -eL bash -c '%s'`, strings.ReplaceAll(command, "'", "'\"'\"'"))

	// Build SSH command based on authentication method
	if server.KeyPath != "" {
		// Use SSH key authentication
		args := []string{}
		if forceTTY {
			args = append(args, "-tt")
		}
		args = append(args,
			"-i", server.KeyPath,
			"-o", "StrictHostKeyChecking=no",
			"-p", fmt.Sprintf("%d", server.Port),
			fmt.Sprintf("%s@%s", server.User, server.Host),
			wrappedCommand,
		)
		cmd = exec.Command("ssh", args...)
	} else if server.Password != "" {
		// Use password authentication with sshpass
		args := []string{"-p", server.Password, "ssh"}
		if forceTTY {
			args = append(args, "-tt")
		}
		args = append(args,
			"-o", "StrictHostKeyChecking=no",
			"-p", fmt.Sprintf("%d", server.Port),
			fmt.Sprintf("%s@%s", server.User, server.Host),
			wrappedCommand,
		)
		cmd = exec.Command("sshpass", args...)
	} else {
		// Try without password (assuming SSH key is in default location)
		args := []string{}
		if forceTTY {
			args = append(args, "-tt")
		}
		args = append(args,
			"-o", "StrictHostKeyChecking=no",
			"-p", fmt.Sprintf("%d", server.Port),
			fmt.Sprintf("%s@%s", server.User, server.Host),
			wrappedCommand,
		)
		cmd = exec.Command("ssh", args...)
	}

	// If no callback, use simple CombinedOutput
	if callback == nil {
		output, err := cmd.CombinedOutput()
		if err != nil {
			return string(output), fmt.Errorf("command execution failed: %v, output: %s", err, string(output))
		}
		return string(output), nil
	}

	// With callback, use pipes for real-time output
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stdout pipe: %v", err)
	}
	stderr, err := cmd.StderrPipe()
	if err != nil {
		return "", fmt.Errorf("failed to create stderr pipe: %v", err)
	}

	// Start command
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("failed to start command: %v", err)
	}

	// Read output in real-time
	var outputBuffer strings.Builder
	var wg sync.WaitGroup

	splitOnLineOrCR := func(data []byte, atEOF bool) (advance int, token []byte, err error) {
		for i, b := range data {
			if b == '\n' || b == '\r' {
				if i == 0 {
					return 1, nil, nil
				}
				return i + 1, data[:i], nil
			}
		}
		if atEOF && len(data) > 0 {
			return len(data), data, nil
		}
		return 0, nil, nil
	}

	readPipe := func(pipe io.Reader) {
		defer wg.Done()
		scanner := bufio.NewScanner(pipe)
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		scanner.Split(splitOnLineOrCR)
		for scanner.Scan() {
			line := strings.TrimSpace(strings.ReplaceAll(scanner.Text(), "\r", ""))
			if line == "" {
				continue
			}
			outputBuffer.WriteString(line + "\n")
			if callback != nil {
				callback(line)
			}
		}
	}

	wg.Add(2)
	go readPipe(stdout)
	go readPipe(stderr)
	wg.Wait()

	// Wait for command to complete
	err = cmd.Wait()
	output := outputBuffer.String()
	if err != nil {
		return output, fmt.Errorf("command execution failed: %v, output: %s", err, output)
	}

	return output, nil
}

func (s *ProjectService) resolveTargetServer(projectServerID string, overrideServerID string, serverService *ServerService) (*models.Server, error) {
	targetServerID := strings.TrimSpace(overrideServerID)
	if targetServerID == "" {
		targetServerID = strings.TrimSpace(projectServerID)
	}

	if targetServerID == "" {
		return nil, fmt.Errorf("项目未配置构建服务器")
	}

	servers, err := serverService.GetServers()
	if err != nil {
		return nil, fmt.Errorf("获取服务器信息失败: %v", err)
	}

	for i := range servers {
		if servers[i].ID.Hex() == targetServerID || servers[i].Name == targetServerID {
			return &servers[i], nil
		}
	}

	return nil, fmt.Errorf("服务器不存在")
}

// GetRemoteProjectsYAML reads projects.yaml from remote server's project directory
func (s *ProjectService) GetRemoteProjectsYAML(projectName string, serverID string, serverService *ServerService) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Get project from database
	project, err := s.mongoDB.FindProjectByName(ctx, projectName)
	if err != nil {
		return "", fmt.Errorf("项目 '%s' 不存在", projectName)
	}

	server, err := s.resolveTargetServer(project.Server, serverID, serverService)
	if err != nil {
		return "", err
	}

	// Determine project path
	projectPath := project.ClonePath
	if projectPath == "" {
		projectPath = "/opt/projects/" + project.Name
	}

	// Read projects.yaml from remote server
	readCmd := fmt.Sprintf("cat %s/projects.yaml 2>/dev/null || cat %s/project.yaml 2>/dev/null || echo 'FILE_NOT_FOUND'", projectPath, projectPath)
	output, err := executeSSHCommand(server, readCmd)
	if err != nil {
		return "", fmt.Errorf("读取远程配置文件失败: %v", err)
	}

	if strings.TrimSpace(output) == "FILE_NOT_FOUND" {
		return "", fmt.Errorf("远程项目目录中不存在 projects.yaml 文件")
	}

	return output, nil
}

// SaveRemoteProjectsYAML saves content to projects.yaml on remote server
func (s *ProjectService) SaveRemoteProjectsYAML(projectName string, content string, serverID string, serverService *ServerService) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Get project from database
	project, err := s.mongoDB.FindProjectByName(ctx, projectName)
	if err != nil {
		return fmt.Errorf("项目 '%s' 不存在", projectName)
	}

	server, err := s.resolveTargetServer(project.Server, serverID, serverService)
	if err != nil {
		return err
	}

	// Determine project path
	projectPath := project.ClonePath
	if projectPath == "" {
		projectPath = "/opt/projects/" + project.Name
	}

	// Escape content for shell
	escapedContent := strings.ReplaceAll(content, "'", "'\"'\"'")

	// Write projects.yaml to remote server
	writeCmd := fmt.Sprintf("cat > %s/projects.yaml << 'EOFYAML'\n%s\nEOFYAML", projectPath, content)

	// Use base64 encoding to avoid shell escaping issues
	encodedContent := base64.StdEncoding.EncodeToString([]byte(content))
	writeCmd = fmt.Sprintf("echo '%s' | base64 -d > %s/projects.yaml", encodedContent, projectPath)

	_, err = executeSSHCommand(server, writeCmd)
	if err != nil {
		return fmt.Errorf("写入远程配置文件失败: %v", err)
	}

	// Suppress unused variable warning
	_ = escapedContent

	return nil
}

// GetRemoteProjectsYAMLParsed reads and parses projects.yaml from remote server
func (s *ProjectService) GetRemoteProjectsYAMLParsed(projectName string, serverID string, serverService *ServerService) ([]map[string]interface{}, error) {
	content, err := s.GetRemoteProjectsYAML(projectName, serverID, serverService)
	if err != nil {
		return nil, err
	}

	// Parse YAML content
	var config struct {
		Projects []map[string]interface{} `yaml:"projects"`
	}

	if err := yaml.Unmarshal([]byte(content), &config); err != nil {
		return nil, fmt.Errorf("解析 YAML 文件失败: %v", err)
	}

	return config.Projects, nil
}

// GetRemoteGitBranchesAndTags fetches branches and tags from a git repository via SSH
func (s *ProjectService) GetRemoteGitBranchesAndTags(projectName string, repoURL string, serverID string, serverService *ServerService) (map[string]interface{}, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Get project from database
	project, err := s.mongoDB.FindProjectByName(ctx, projectName)
	if err != nil {
		return nil, fmt.Errorf("项目 '%s' 不存在", projectName)
	}

	server, err := s.resolveTargetServer(project.Server, serverID, serverService)
	if err != nil {
		return nil, err
	}

	// Use git ls-remote to get branches and tags from the repository
	// This doesn't require cloning the repository
	lsRemoteCmd := fmt.Sprintf("git ls-remote --heads --tags '%s' 2>/dev/null", repoURL)
	output, err := executeSSHCommand(server, lsRemoteCmd)
	if err != nil {
		return nil, fmt.Errorf("获取远程仓库信息失败: %v", err)
	}

	branches := []string{}
	tags := []string{}

	lines := strings.Split(strings.TrimSpace(output), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		if len(parts) < 2 {
			continue
		}
		ref := parts[1]

		// Parse branches (refs/heads/*)
		if strings.HasPrefix(ref, "refs/heads/") {
			branch := strings.TrimPrefix(ref, "refs/heads/")
			branches = append(branches, branch)
		}

		// Parse tags (refs/tags/*)
		if strings.HasPrefix(ref, "refs/tags/") {
			tag := strings.TrimPrefix(ref, "refs/tags/")
			// Remove ^{} suffix from annotated tags
			tag = strings.TrimSuffix(tag, "^{}")
			// Avoid duplicates
			if len(tags) == 0 || tags[len(tags)-1] != tag {
				tags = append(tags, tag)
			}
		}
	}

	return map[string]interface{}{
		"branches": branches,
		"tags":     tags,
	}, nil
}
