package database

import (
	"context"
	"fmt"
	"time"

	"install-platform/internal/config"
	"install-platform/internal/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// MongoDB represents MongoDB connection
type MongoDB struct {
	client                   *mongo.Client
	database                 *mongo.Database
	serverCollection         *mongo.Collection
	projectCollection        *mongo.Collection
	gitRepoCollection        *mongo.Collection
	buildHistoryCollection   *mongo.Collection
	environmentCollection    *mongo.Collection
	installHistoryCollection *mongo.Collection
	userCollection           *mongo.Collection
}

// Server represents server information stored in MongoDB
type Server = models.Server

// Project represents project information stored in MongoDB
type Project = models.Project

// GitRepository represents git repository information stored in MongoDB
type GitRepository struct {
	Name          string    `bson:"name" json:"name"`
	URL           string    `bson:"url" json:"url"`
	LocalPath     string    `bson:"local_path" json:"local_path"`
	CurrentBranch string    `bson:"current_branch" json:"current_branch"`
	DefaultBranch string    `bson:"default_branch" json:"default_branch"`
	LastUpdated   time.Time `bson:"last_updated" json:"last_updated"`
	Tags          []string  `bson:"tags" json:"tags"`
	Branches      []string  `bson:"branches" json:"branches"`
}

// BuildServiceInfo represents service information in build history
type BuildServiceInfo struct {
	Name  string `bson:"name" json:"name"`
	Repo  string `bson:"repo" json:"repo"`
	Tag   string `bson:"tag" json:"tag"`
	Image string `bson:"image" json:"image"`
}

// BuildHistory represents build history information stored in MongoDB
type BuildHistory struct {
	ID              string             `bson:"_id,omitempty" json:"id"`
	ProjectName     string             `bson:"project_name" json:"project_name"`
	Tag             string             `bson:"tag" json:"tag"`
	Branch          string             `bson:"branch" json:"branch"`
	Status          string             `bson:"status" json:"status"` // pending, building, success, failed
	Server          string             `bson:"server" json:"server"`
	ServerName      string             `bson:"server_name" json:"server_name"`
	Registry        string             `bson:"registry" json:"registry"`
	Environment     string             `bson:"environment" json:"environment"`           // 环境ID
	EnvironmentName string             `bson:"environment_name" json:"environment_name"` // 环境名称
	StartTime       time.Time          `bson:"start_time" json:"start_time"`
	EndTime         *time.Time         `bson:"end_time,omitempty" json:"end_time,omitempty"`
	Duration        int                `bson:"duration" json:"duration"` // in seconds
	Log             string             `bson:"log" json:"log"`
	Error           string             `bson:"error,omitempty" json:"error,omitempty"`
	Services        []string           `bson:"services" json:"services"`               // dependent service names (for backward compatibility)
	ServiceDetails  []BuildServiceInfo `bson:"service_details" json:"service_details"` // detailed service info with tags
}

// NewMongoDB creates a new MongoDB connection
func NewMongoDB(cfg *config.Config) (*MongoDB, error) {
	// 1. 创建客户端
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	// 2. 配置客户端连接选项
	client, err := mongo.Connect(ctx, options.Client().ApplyURI(cfg.Database.MongoDB.URI))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to MongoDB: %w", err)
	}
	// 3. 验证连接
	if err := client.Ping(ctx, nil); err != nil {
		return nil, fmt.Errorf("failed to ping MongoDB: %w", err)
	}

	database := client.Database(cfg.Database.MongoDB.Database)
	serverCollection := database.Collection(cfg.Database.MongoDB.Collection["servers"])
	projectCollection := database.Collection(cfg.Database.MongoDB.Collection["projects"])
	gitRepoCollection := database.Collection("git_repositories")
	buildHistoryCollection := database.Collection("build_history")
	environmentCollection := database.Collection("environments")
	installHistoryCollection := database.Collection("install_history")
	userCollection := database.Collection("users")

	return &MongoDB{
		client:                   client,
		database:                 database,
		serverCollection:         serverCollection,
		projectCollection:        projectCollection,
		gitRepoCollection:        gitRepoCollection,
		buildHistoryCollection:   buildHistoryCollection,
		environmentCollection:    environmentCollection,
		installHistoryCollection: installHistoryCollection,
		userCollection:           userCollection,
	}, nil
}

// Close closes the MongoDB connection
func (m *MongoDB) Close(ctx context.Context) error {
	return m.client.Disconnect(ctx)
}

// InsertServer inserts a new server
func (m *MongoDB) InsertServer(ctx context.Context, server *Server) error {
	server.CreatedAt = time.Now()
	server.UpdatedAt = time.Now()
	server.Status = "unknown"

	_, err := m.serverCollection.InsertOne(ctx, server)
	return err
}

// FindServers finds all servers
func (m *MongoDB) FindServers(ctx context.Context) ([]Server, error) {
	cursor, err := m.serverCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var servers []Server
	if err = cursor.All(ctx, &servers); err != nil {
		return nil, err
	}

	return servers, nil
}

// FindServerByID finds a server by ID
func (m *MongoDB) FindServerByID(ctx context.Context, id string) (*Server, error) {
	var server Server

	// Convert string ID to ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid server ID format: %v", err)
	}

	err = m.serverCollection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&server)
	if err != nil {
		return nil, err
	}
	return &server, nil
}

// UpdateServer updates a server
func (m *MongoDB) UpdateServer(ctx context.Context, id string, update bson.M) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid server ID format: %v", err)
	}

	update["updated_at"] = time.Now()
	_, err = m.serverCollection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": update})
	return err
}

// DeleteServer deletes a server
func (m *MongoDB) DeleteServer(ctx context.Context, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid server ID format: %v", err)
	}

	_, err = m.serverCollection.DeleteOne(ctx, bson.M{"_id": objectID})
	return err
}

// InsertProject inserts a new project
func (m *MongoDB) InsertProject(ctx context.Context, project *Project) error {
	project.CreatedAt = time.Now()
	project.UpdatedAt = time.Now()

	_, err := m.projectCollection.InsertOne(ctx, project)
	return err
}

// FindProjects finds all projects
func (m *MongoDB) FindProjects(ctx context.Context) ([]Project, error) {
	cursor, err := m.projectCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var projects []Project
	if err = cursor.All(ctx, &projects); err != nil {
		return nil, err
	}

	return projects, nil
}

// FindProjectByName finds a project by name
func (m *MongoDB) FindProjectByName(ctx context.Context, name string) (*Project, error) {
	var project Project
	err := m.projectCollection.FindOne(ctx, bson.M{"name": name}).Decode(&project)
	if err != nil {
		return nil, err
	}
	return &project, nil
}

// UpdateProject updates a project
func (m *MongoDB) UpdateProject(ctx context.Context, id string, update bson.M) error {
	update["updated_at"] = time.Now()

	// 尝试将 id 解析为 ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err == nil {
		// 如果是有效的 ObjectID，使用 ObjectID 查询
		_, err = m.projectCollection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": update})
	} else {
		// 否则使用字符串 ID 查询
		_, err = m.projectCollection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	}
	return err
}

// DeleteProject deletes a project
func (m *MongoDB) DeleteProject(ctx context.Context, id string) error {
	// 尝试将 id 解析为 ObjectID
	objectID, err := primitive.ObjectIDFromHex(id)
	if err == nil {
		// 如果是有效的 ObjectID，使用 ObjectID 查询
		_, err = m.projectCollection.DeleteOne(ctx, bson.M{"_id": objectID})
	} else {
		// 否则使用字符串 ID 查询
		_, err = m.projectCollection.DeleteOne(ctx, bson.M{"_id": id})
	}
	return err
}

// DeleteAllProjects deletes all projects
func (m *MongoDB) DeleteAllProjects(ctx context.Context) error {
	_, err := m.projectCollection.DeleteMany(ctx, bson.M{})
	return err
}

// Git Repository operations

// InsertGitRepository inserts a new git repository
func (m *MongoDB) InsertGitRepository(ctx context.Context, repo *GitRepository) error {
	repo.LastUpdated = time.Now()
	_, err := m.gitRepoCollection.InsertOne(ctx, repo)
	return err
}

// FindGitRepositories returns all git repositories
func (m *MongoDB) FindGitRepositories(ctx context.Context) ([]*GitRepository, error) {
	cursor, err := m.gitRepoCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var repos []*GitRepository
	if err = cursor.All(ctx, &repos); err != nil {
		return nil, err
	}
	return repos, nil
}

// FindGitRepositoryByName finds a git repository by name
func (m *MongoDB) FindGitRepositoryByName(ctx context.Context, name string) (*GitRepository, error) {
	var repo GitRepository
	err := m.gitRepoCollection.FindOne(ctx, bson.M{"name": name}).Decode(&repo)
	if err != nil {
		return nil, err
	}
	return &repo, nil
}

// UpdateGitRepository updates a git repository
func (m *MongoDB) UpdateGitRepository(ctx context.Context, name string, update *GitRepository) error {
	update.LastUpdated = time.Now()
	_, err := m.gitRepoCollection.ReplaceOne(ctx, bson.M{"name": name}, update)
	return err
}

// DeleteGitRepository deletes a git repository
func (m *MongoDB) DeleteGitRepository(ctx context.Context, name string) error {
	_, err := m.gitRepoCollection.DeleteOne(ctx, bson.M{"name": name})
	return err
}

// Build History operations

// InsertBuildHistory inserts a new build history record
func (m *MongoDB) InsertBuildHistory(ctx context.Context, build *BuildHistory) error {
	// Generate a string ID if not set
	if build.ID == "" {
		build.ID = primitive.NewObjectID().Hex()
	}
	build.StartTime = time.Now()
	_, err := m.buildHistoryCollection.InsertOne(ctx, build)
	return err
}

// FindBuildHistoryByProject finds build history for a specific project, sorted by start_time descending
func (m *MongoDB) FindBuildHistoryByProject(ctx context.Context, projectName string) ([]*BuildHistory, error) {
	opts := options.Find().SetSort(bson.D{{Key: "start_time", Value: -1}})
	cursor, err := m.buildHistoryCollection.Find(ctx, bson.M{"project_name": projectName}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var builds []*BuildHistory
	if err = cursor.All(ctx, &builds); err != nil {
		return nil, err
	}
	return builds, nil
}

// UpdateBuildHistory updates a build history record
func (m *MongoDB) UpdateBuildHistory(ctx context.Context, id string, update bson.M) error {
	// Separate fields to set and fields to unset
	setFields := bson.M{}
	unsetFields := bson.M{}

	for key, value := range update {
		if value == nil {
			unsetFields[key] = ""
		} else {
			setFields[key] = value
		}
	}

	// Calculate duration if end_time is provided and not nil
	if endTime, ok := setFields["end_time"]; ok {
		// Get the build history to retrieve start_time
		var build BuildHistory
		err := m.buildHistoryCollection.FindOne(ctx, bson.M{"_id": id}).Decode(&build)
		if err == nil && !build.StartTime.IsZero() {
			duration := endTime.(time.Time).Sub(build.StartTime).Seconds()
			setFields["duration"] = int(duration)
		}
	}

	// Build the update document
	updateDoc := bson.M{}
	if len(setFields) > 0 {
		updateDoc["$set"] = setFields
	}
	if len(unsetFields) > 0 {
		updateDoc["$unset"] = unsetFields
	}

	if len(updateDoc) == 0 {
		return nil
	}

	_, err := m.buildHistoryCollection.UpdateOne(ctx, bson.M{"_id": id}, updateDoc)
	if err != nil {
		// 如果字符串 ID 没找到，尝试用 ObjectID
		if oid, parseErr := primitive.ObjectIDFromHex(id); parseErr == nil {
			_, err = m.buildHistoryCollection.UpdateOne(ctx, bson.M{"_id": oid}, updateDoc)
		}
	}
	return err
}

// FindBuildHistory finds a build history record by ID
func (m *MongoDB) FindBuildHistory(ctx context.Context, id string) (*BuildHistory, error) {
	var build BuildHistory

	// 先尝试用字符串 ID 查询
	err := m.buildHistoryCollection.FindOne(ctx, bson.M{"_id": id}).Decode(&build)
	if err != nil {
		// 如果失败，尝试用 ObjectID 查询（兼容旧记录）
		if oid, parseErr := primitive.ObjectIDFromHex(id); parseErr == nil {
			err = m.buildHistoryCollection.FindOne(ctx, bson.M{"_id": oid}).Decode(&build)
			if err != nil {
				return nil, err
			}
			// 将 ObjectID 转换为字符串格式返回
			build.ID = oid.Hex()
			return &build, nil
		}
		return nil, err
	}
	return &build, nil
}

// DeleteBuildHistory deletes a build history record by ID.
func (m *MongoDB) DeleteBuildHistory(ctx context.Context, id string) error {
	_, err := m.buildHistoryCollection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil {
		return err
	}

	if oid, parseErr := primitive.ObjectIDFromHex(id); parseErr == nil {
		_, _ = m.buildHistoryCollection.DeleteOne(ctx, bson.M{"_id": oid})
	}

	return nil
}

// Environment operations

// InsertEnvironment inserts a new environment
func (m *MongoDB) InsertEnvironment(ctx context.Context, env *models.Environment) error {
	env.CreatedAt = time.Now()
	env.UpdatedAt = time.Now()
	result, err := m.environmentCollection.InsertOne(ctx, env)
	if err != nil {
		return err
	}
	env.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

// FindEnvironments returns all environments
func (m *MongoDB) FindEnvironments(ctx context.Context) ([]models.Environment, error) {
	cursor, err := m.environmentCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var environments []models.Environment
	if err = cursor.All(ctx, &environments); err != nil {
		return nil, err
	}

	// 返回空数组而不是 nil
	if environments == nil {
		environments = []models.Environment{}
	}

	return environments, nil
}

// FindEnvironmentByID finds an environment by ID
func (m *MongoDB) FindEnvironmentByID(ctx context.Context, id primitive.ObjectID) (*models.Environment, error) {
	var env models.Environment
	err := m.environmentCollection.FindOne(ctx, bson.M{"_id": id}).Decode(&env)
	if err != nil {
		return nil, err
	}
	return &env, nil
}

// FindEnvironmentByName finds an environment by name
func (m *MongoDB) FindEnvironmentByName(ctx context.Context, name string) (*models.Environment, error) {
	var env models.Environment
	err := m.environmentCollection.FindOne(ctx, bson.M{"name": name}).Decode(&env)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, nil
		}
		return nil, err
	}
	return &env, nil
}

// UpdateEnvironment updates an environment
func (m *MongoDB) UpdateEnvironment(ctx context.Context, id primitive.ObjectID, update map[string]interface{}) error {
	update["updated_at"] = time.Now()
	_, err := m.environmentCollection.UpdateOne(ctx, bson.M{"_id": id}, bson.M{"$set": update})
	return err
}

// DeleteEnvironment deletes an environment
func (m *MongoDB) DeleteEnvironment(ctx context.Context, id primitive.ObjectID) error {
	_, err := m.environmentCollection.DeleteOne(ctx, bson.M{"_id": id})
	return err
}

// ==================== InstallHistory Operations ====================

// InsertInstallHistory inserts a new install history record
func (m *MongoDB) InsertInstallHistory(ctx context.Context, history *models.InstallHistory) (string, error) {
	result, err := m.installHistoryCollection.InsertOne(ctx, history)
	if err != nil {
		return "", err
	}

	// Return the inserted ID
	if oid, ok := result.InsertedID.(primitive.ObjectID); ok {
		return oid.Hex(), nil
	}
	return "", nil
}

// FindInstallHistories finds all install histories with optional limit
func (m *MongoDB) FindInstallHistories(ctx context.Context, limit int64) ([]models.InstallHistory, error) {
	opts := options.Find().SetSort(bson.D{{Key: "start_time", Value: -1}})
	if limit > 0 {
		opts.SetLimit(limit)
	}

	cursor, err := m.installHistoryCollection.Find(ctx, bson.M{}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var histories []models.InstallHistory
	if err = cursor.All(ctx, &histories); err != nil {
		return nil, err
	}

	// 返回空数组而不是 nil
	if histories == nil {
		histories = []models.InstallHistory{}
	}

	return histories, nil
}

// FindInstallHistoryByID finds an install history by ID
func (m *MongoDB) FindInstallHistoryByID(ctx context.Context, id string) (*models.InstallHistory, error) {
	var history models.InstallHistory

	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid install history ID format: %v", err)
	}

	err = m.installHistoryCollection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&history)
	if err != nil {
		return nil, err
	}
	return &history, nil
}

// UpdateInstallHistory updates an install history record
func (m *MongoDB) UpdateInstallHistory(ctx context.Context, id string, update map[string]interface{}) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid install history ID format: %v", err)
	}

	_, err = m.installHistoryCollection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": update})
	return err
}

// AppendInstallLog appends log content to an install history record
func (m *MongoDB) AppendInstallLog(ctx context.Context, id string, logContent string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid install history ID format: %v", err)
	}

	_, err = m.installHistoryCollection.UpdateOne(
		ctx,
		bson.M{"_id": objectID},
		bson.M{"$set": bson.M{"log": logContent}},
	)
	return err
}

// DeleteInstallHistory deletes an install history record
func (m *MongoDB) DeleteInstallHistory(ctx context.Context, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid install history ID format: %v", err)
	}

	_, err = m.installHistoryCollection.DeleteOne(ctx, bson.M{"_id": objectID})
	return err
}

// FindInstallHistoriesByProject finds install histories by project ID
func (m *MongoDB) FindInstallHistoriesByProject(ctx context.Context, projectID string) ([]models.InstallHistory, error) {
	opts := options.Find().SetSort(bson.D{{Key: "start_time", Value: -1}})

	cursor, err := m.installHistoryCollection.Find(ctx, bson.M{"project_id": projectID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var histories []models.InstallHistory
	if err = cursor.All(ctx, &histories); err != nil {
		return nil, err
	}

	if histories == nil {
		histories = []models.InstallHistory{}
	}

	return histories, nil
}

// FindInstallHistoriesByServer finds install histories by server ID
func (m *MongoDB) FindInstallHistoriesByServer(ctx context.Context, serverID string) ([]models.InstallHistory, error) {
	opts := options.Find().SetSort(bson.D{{Key: "start_time", Value: -1}})

	cursor, err := m.installHistoryCollection.Find(ctx, bson.M{"server_id": serverID}, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var histories []models.InstallHistory
	if err = cursor.All(ctx, &histories); err != nil {
		return nil, err
	}

	if histories == nil {
		histories = []models.InstallHistory{}
	}

	return histories, nil
}

// ==================== User Operations ====================

// InsertUser inserts a new user
func (m *MongoDB) InsertUser(ctx context.Context, user *models.User) error {
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()
	if user.Status == "" {
		user.Status = "active"
	}

	_, err := m.userCollection.InsertOne(ctx, user)
	return err
}

// FindUserByUsername finds a user by username
func (m *MongoDB) FindUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	err := m.userCollection.FindOne(ctx, bson.M{"username": username}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindUserByID finds a user by ID
func (m *MongoDB) FindUserByID(ctx context.Context, id string) (*models.User, error) {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, fmt.Errorf("invalid user ID format: %v", err)
	}

	var user models.User
	err = m.userCollection.FindOne(ctx, bson.M{"_id": objectID}).Decode(&user)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// FindUsers finds all users
func (m *MongoDB) FindUsers(ctx context.Context) ([]models.User, error) {
	cursor, err := m.userCollection.Find(ctx, bson.M{})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var users []models.User
	if err = cursor.All(ctx, &users); err != nil {
		return nil, err
	}

	if users == nil {
		users = []models.User{}
	}

	return users, nil
}

// UpdateUser updates a user
func (m *MongoDB) UpdateUser(ctx context.Context, id string, update bson.M) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %v", err)
	}

	update["updated_at"] = time.Now()
	_, err = m.userCollection.UpdateOne(ctx, bson.M{"_id": objectID}, bson.M{"$set": update})
	return err
}

// DeleteUser deletes a user
func (m *MongoDB) DeleteUser(ctx context.Context, id string) error {
	objectID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return fmt.Errorf("invalid user ID format: %v", err)
	}

	_, err = m.userCollection.DeleteOne(ctx, bson.M{"_id": objectID})
	return err
}

// CountUsers counts the number of users
func (m *MongoDB) CountUsers(ctx context.Context) (int64, error) {
	return m.userCollection.CountDocuments(ctx, bson.M{})
}
