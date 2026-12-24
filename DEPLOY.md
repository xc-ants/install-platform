# 部署说明

本应用使用Vue 3 + Vite构建的SPA（单页面应用），需要配置服务器支持HTML5 History路由模式。

## 🚨 路由问题解决

### 问题描述
当直接访问子页面（如 `/projects`）或刷新页面时，出现404错误或加载SVG文件失败。

### 解决方案

#### 1. 开发环境
Vite开发服务器已配置SPA支持：
```javascript
// vite.config.js
server: {
  historyApiFallback: true
}
```

#### 2. 生产环境

**方法一：使用Node.js服务器（推荐）**
```bash
# 安装依赖
npm install express http-proxy-middleware connect-history-api-fallback

# 启动服务器
node server.js
```

**方法二：Nginx配置**
```nginx
server {
    listen 80;
    server_name your-domain.com;
    root /var/www/html/dist;
    
    # SPA路由支持
    location / {
        try_files $uri $uri/ /index.html;
    }
    
    # API代理
    location /api/ {
        proxy_pass http://localhost:8080/;
        rewrite ^/api/(.*)$ /$1 break;
    }
}
```

**方法三：Apache配置**
```apache
<IfModule mod_rewrite.c>
    RewriteEngine On
    RewriteBase /
    RewriteRule ^index\.html$ - [L]
    RewriteCond %{REQUEST_FILENAME} !-f
    RewriteCond %{REQUEST_FILENAME} !-d
    RewriteCond %{REQUEST_URI} !^/api/
    RewriteRule . /index.html [L]
</IfModule>
```

## 📦 部署步骤

### 1. 构建应用
```bash
# 生产环境构建
npm run build

# 或测试环境构建
npm run build:test
```

### 2. 配置环境变量
创建对应的环境配置文件或设置系统环境变量：
```bash
export VITE_API_BASE_URL=https://api.your-domain.com
export VITE_APP_TITLE=RM构建系统
```

### 3. 部署到服务器

#### Node.js部署
1. 将`dist`目录上传到服务器
2. 安装依赖：`npm install express http-proxy-middleware connect-history-api-fallback`
3. 复制`server.js`到服务器根目录
4. 启动服务：`node server.js`

#### Nginx部署
1. 将`dist`目录内容上传到`/var/www/html/dist`
2. 复制`nginx.conf`配置到Nginx配置目录
3. 重新加载Nginx：`nginx -s reload`

#### Apache部署
1. 将`dist`目录内容上传到Apache的Web根目录
2. 启用mod_rewrite模块：`a2enmod rewrite`
3. 复制`apache.conf`配置到虚拟主机配置
4. 重启Apache：`systemctl restart apache2`

## 🌐 环境配置

### 开发环境
```bash
npm run dev
# 访问: http://localhost:3000
```

### 测试环境
```bash
npm run dev:test
# 访问: http://localhost:3000
```

### 生产环境
```bash
npm run build
npm run preview
# 访问: http://localhost:4173
```

## 🔧 常见问题

### 1. 路由404
- 确保服务器配置了SPA路由回退
- 检查文件路径是否正确

### 2. API请求失败
- 检查API代理配置
- 确认API服务器地址正确
- 查看浏览器控制台网络面板

### 3. 静态资源404
- 确认静态资源路径正确
- 检查Nginx/Apache的静态资源配置

### 4. CORS错误
- 配置服务器允许跨域请求
- 检查API代理的CORS设置

## 📋 检查清单

部署完成后，请检查以下功能：

- [ ] 首页正常加载
- [ ] 点击侧边栏导航可以跳转
- [ ] 刷新子页面不会出现404
- [ ] API请求正常响应
- [ ] 静态资源（CSS、JS、图片）正常加载
- [ ] 登录/登出功能正常
- [ ] 移动端响应式正常

## 🔄 热重载更新

### 开发环境热重载
开发环境支持自动热重载，修改代码后自动刷新页面。

### 生产环境更新
1. 重新构建：`npm run build`
2. 上传新的`dist`目录
3. 重启服务器

## 📊 性能优化

### 1. 开启Gzip压缩
```nginx
gzip on;
gzip_types text/plain text/css application/javascript;
```

### 2. 静态资源缓存
```nginx
location ~* \.(js|css|png|jpg|jpeg|gif|ico|svg)$ {
    expires 1y;
    add_header Cache-Control "public, immutable";
}
```

### 3. 启用HTTPS
使用Let's Encrypt或其他SSL证书配置HTTPS。

## 🚀 高级配置

### 1. 多环境部署
使用Docker容器化部署，支持多环境一键切换。

### 2. 负载均衡
使用Nginx或云服务的负载均衡功能。

### 3. CDN加速
使用CDN加速静态资源加载。

如有问题，请检查浏览器控制台的错误信息，并根据错误信息进行相应配置调整。