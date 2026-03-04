# 环境变量配置指南

## 概述

为了提高项目的安全性，所有敏感信息（如数据库密码、API密钥等）现在都通过环境变量进行管理。

## 快速开始

### 1. 复制环境变量模板

```bash
cp .env.example .env
```

### 2. 编辑 .env 文件

根据你的实际环境配置以下变量：

```env
# Application Configuration
APP_NAME=itying gin
APP_MODE=development
LOG_LEVEL=DEBUG

# MySQL Configuration
MYSQL_HOST=127.0.0.1
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=your_mysql_password_here
MYSQL_DATABASE=beego

# Redis Configuration
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# OSS Configuration
OSS_STATUS=0
OSS_ENDPOINT=your_oss_endpoint_here
OSS_ACCESS_KEY_ID=your_access_key_here
OSS_ACCESS_KEY_SECRET=your_access_key_secret_here
OSS_BUCKET=your_bucket_name_here

# Cookie/Session Configuration
COOKIE_SECRET=your_cookie_secret_here
```

### 3. 配置说明

#### 应用配置
- `APP_NAME`: 应用名称
- `APP_MODE`: 运行模式 (development/production)
- `LOG_LEVEL`: 日志级别

#### MySQL配置
- `MYSQL_HOST`: MySQL服务器地址
- `MYSQL_PORT`: MySQL端口
- `MYSQL_USER`: MySQL用户名
- `MYSQL_PASSWORD`: MySQL密码
- `MYSQL_DATABASE`: 数据库名称

#### Redis配置
- `REDIS_HOST`: Redis服务器地址
- `REDIS_PORT`: Redis端口
- `REDIS_PASSWORD`: Redis密码（如果没有密码留空）
- `REDIS_DB`: Redis数据库编号

#### OSS配置
- `OSS_STATUS`: OSS状态 (1=启用, 0=禁用)
- `OSS_ENDPOINT`: OSS端点地址
- `OSS_ACCESS_KEY_ID`: OSS访问密钥ID
- `OSS_ACCESS_KEY_SECRET`: OSS访问密钥Secret
- `OSS_BUCKET`: OSS存储桶名称

#### Cookie配置
- `COOKIE_SECRET`: Cookie加密密钥（建议使用复杂的随机字符串）

## 安全注意事项

1. **不要将 .env 文件提交到版本控制系统**
   - .env 文件已在 .gitignore 中被忽略
   - 只提交 .env.example 作为模板

2. **生产环境配置**
   - 在生产环境中，建议直接设置系统环境变量，而不是使用 .env 文件
   - 确保 COOKIE_SECRET 使用强随机字符串
   - 定期更换密钥和密码

3. **密钥生成**
   - 可以使用以下命令生成安全的随机密钥：
     ```bash
     # Linux/Mac
     openssl rand -base64 32

     # Windows PowerShell
     [System.Web.Security.Membership]::GeneratePassword(32, 5)
     ```

## 故障排除

### 问题：应用无法连接数据库
- 检查 .env 文件中的数据库配置是否正确
- 确保数据库服务正在运行
- 验证用户名和密码是否正确

### 问题：环境变量未生效
- 确保 .env 文件位于项目根目录
- 检查文件名是否正确（应该是 .env 而不是 .env.txt）
- 确认环境变量名称拼写正确

## 迁移说明

如果你之前使用 conf/app.ini 配置文件，请注意：
- 所有敏感配置现在都通过环境变量管理
- conf/app.ini 文件已被添加到 .gitignore
- 建议删除或备份旧的配置文件
