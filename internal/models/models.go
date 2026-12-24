package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Server represents server information stored in MongoDB
type Server struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Host      string             `bson:"host" json:"host"`
	Port      int                `bson:"port" json:"port"`
	User      string             `bson:"user" json:"user"`
	KeyPath   string             `bson:"key_path,omitempty" json:"key_path,omitempty"`
	Password  string             `bson:"password,omitempty" json:"password,omitempty"`
	Status    string             `bson:"status" json:"status"`
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

// Project represents project information stored in MongoDB
type Project struct {
	ID          string    `bson:"_id,omitempty" json:"id"`
	Name        string    `bson:"name" json:"name"`
	Description string    `bson:"description,omitempty" json:"description,omitempty"`
	Repo        string    `bson:"repo" json:"repo"`
	Tag         string    `bson:"tag" json:"tag"`
	ClonePath   string    `bson:"clone_path" json:"clone_path"`
	Bucket      string    `bson:"bucket" json:"bucket"` // MinIO Bucket 名称
	Server      string    `bson:"server" json:"server"` // 构建服务器ID
	CreatedAt   time.Time `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time `bson:"updated_at" json:"updated_at"`
}

// Environment represents environment configuration for deployment
type Environment struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name        string             `bson:"name" json:"name"`                                   // 环境名称，如 "生产环境"、"测试环境"
	MinioURL    string             `bson:"minio_url" json:"minio_url"`                         // MinIO 地址
	AccessKey   string             `bson:"access_key" json:"access_key"`                       // MinIO Access Key
	SecretKey   string             `bson:"secret_key" json:"secret_key"`                       // MinIO Secret Key
	Bucket      string             `bson:"bucket" json:"bucket"`                               // MinIO Bucket
	Region      string             `bson:"region" json:"region"`                               // MinIO Region
	ArchiveName string             `bson:"archive_name" json:"archive_name"`                   // 归档文件名
	Description string             `bson:"description,omitempty" json:"description,omitempty"` // 环境描述
	CreatedAt   time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt   time.Time          `bson:"updated_at" json:"updated_at"`
}

// InstallHistory represents installation history information stored in MongoDB
type InstallHistory struct {
	ID          string     `bson:"_id,omitempty" json:"id"`
	ProjectID   string     `bson:"project_id" json:"project_id"`                 // 项目ID
	ProjectName string     `bson:"project_name" json:"project_name"`             // 项目名称
	ServerID    string     `bson:"server_id" json:"server_id"`                   // 服务器ID
	ServerName  string     `bson:"server_name" json:"server_name"`               // 服务器名称
	ServerHost  string     `bson:"server_host" json:"server_host"`               // 服务器IP
	Version     string     `bson:"version" json:"version"`                       // 安装版本
	InstallPath string     `bson:"install_path" json:"install_path"`             // 安装路径
	InstallCmd  string     `bson:"install_cmd" json:"install_cmd"`               // 执行的安装命令
	Status      string     `bson:"status" json:"status"`                         // pending, installing, success, failed, cancelled
	Progress    int        `bson:"progress" json:"progress"`                     // 进度百分比 0-100
	Log         string     `bson:"log" json:"log"`                               // 安装日志
	Error       string     `bson:"error,omitempty" json:"error,omitempty"`       // 错误信息
	StartTime   time.Time  `bson:"start_time" json:"start_time"`                 // 创建时间
	EndTime     *time.Time `bson:"end_time,omitempty" json:"end_time,omitempty"` // 完成时间
	Duration    int        `bson:"duration" json:"duration"`                     // 执行时长（秒）
}

// User represents user information stored in MongoDB
type User struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Username  string             `bson:"username" json:"username"`
	Password  string             `bson:"password" json:"-"` // 密码不返回给前端
	Email     string             `bson:"email" json:"email"`
	Role      string             `bson:"role" json:"role"`     // admin, operator, viewer
	Status    string             `bson:"status" json:"status"` // active, disabled
	CreatedAt time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt time.Time          `bson:"updated_at" json:"updated_at"`
}

// User role constants
const (
	RoleAdmin    = "admin"    // 管理员 - 全部权限
	RoleOperator = "operator" // 操作员 - 可执行构建、安装等操作
	RoleViewer   = "viewer"   // 观察者 - 只读权限
)
