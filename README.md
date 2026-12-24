# EDR 本地安装平台

一个基于 Gin 框架的可视化安装平台，用于自动化构建、打包和部署 EDR 本地服务。

## 功能特性

- 🔧 **自动化构建**: 基于 projects.yaml 配置，自动拉取代码、构建 Docker 镜像
- 📦 **一键打包**: 生成完整的安装包，包含所有必要组件
- 🚀 **云端发布**: 自动上传到 MinIO 对象存储，支持版本管理
- ⚙️ **可视化安装**: Web 界面引导安装，提供实时进度和日志
- 📊 **实时监控**: 构建和安装过程的实时进度和日志显示

## 快速开始

### 1. 构建 Docker 镜像

```bash
cd install-platform
docker build -t edr-install-platform .
```

### 2. 运行平台

```bash
docker run -p 8080:8080 -v /opt/local-edr:/opt/local-edr edr-install-platform
```

### 3. 访问平台

打开浏览器访问 `http://localhost:8080`

## API 接口

### 构建相关
- `POST /api/build/start` - 开始构建过程
- `GET /api/build/progress` - 获取构建进度
- `POST /api/build/cancel` - 取消构建
- `GET /api/build/logs` - 获取构建日志
- `GET /api/build/logs/stream` - 流式获取构建日志

### 安装相关
- `POST /api/install` - 开始安装过程
- `GET /api/install-progress` - 获取安装进度
- `POST /api/install/cancel` - 取消安装
- `GET /api/logs` - 获取安装日志

### 包管理
- `GET /api/packages` - 获取包列表
- `POST /api/packages/upload` - 上传包文件
- `GET /api/packages/:id` - 获取包详情

### 系统管理
- `GET /api/status` - 获取系统状态
- `GET /api/system-info` - 获取系统信息
- `GET /api/config` - 获取配置
- `POST /api/config` - 保存配置

## 项目结构

```
install-platform/
├── cmd/
│   └── main.go              # 应用入口
├── internal/
│   ├── handlers/            # HTTP 处理器
│   │   └── handlers.go
│   └── services/            # 业务逻辑服务
│       ├── build.go         # 构建服务
│       ├── install.go       # 安装服务
│       └── package.go       # 包管理服务
├── web/
│   ├── static/              # 静态资源
│   │   ├── css/
│   │   └── js/
│   └── templates/           # HTML 模板
│       ├── index.html
│       └── build.html
├── Dockerfile               # Docker 构建文件
└── go.mod                  # Go 模块文件
```

## 开发

### 本地运行

```bash
# 安装依赖
go mod tidy

# 运行应用
go run cmd/main.go
```

### 构建

```bash
# 构建二进制文件
go build -o install-platform cmd/main.go
```

## 许可证

MIT License