# GinShop02

基于 Gin 框架开发的电商商城系统

## 项目简介

这是一个使用 Go 语言和 Gin 框架开发的电商商城系统，支持商品管理、订单管理、用户管理等功能。

## 技术栈

- **后端框架**: Gin
- **数据库**: MySQL
- **缓存**: Redis
- **对象存储**: 阿里云 OSS
- **模板引擎**: Gin HTML Template

## 功能特性

- 商品管理
- 订单管理
- 用户管理
- 角色权限管理
- 图片上传（支持本地和OSS）
- 商品分类管理
- 购物车功能

## 快速开始

### 环境要求

- Go 1.16+
- MySQL 5.7+
- Redis 3.0+

### 安装步骤

1. 克隆项目
```bash
git clone https://github.com/yourusername/ginshop02.git
cd ginshop02
```

2. 安装依赖
```bash
go mod download
```

3. 配置环境变量
```bash
cp .env.example .env
# 编辑 .env 文件，填入你的配置
```

详细的环境变量配置说明请参考 [ENV_SETUP.md](ENV_SETUP.md)

4. 运行项目
```bash
go run main.go
```

## 项目结构

```
ginshop02/
├── conf/              # 配置文件目录
├── controllers/       # 控制器
│   ├── admin/        # 后台管理控制器
│   ├── api/          # API控制器
│   └── itying/       # 其他控制器
├── middleware/       # 中间件
├── models/           # 数据模型
├── routers/          # 路由配置
├── static/           # 静态资源
├── templates/        # 模板文件
└── main.go          # 主程序入口
```

## 配置说明

### 数据库配置

在 .env 文件中配置数据库连接信息：

```env
MYSQL_HOST=127.0.0.1
MYSQL_PORT=3306
MYSQL_USER=root
MYSQL_PASSWORD=your_password
MYSQL_DATABASE=beego
```

### Redis配置

```env
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
```

### OSS配置（可选）

如果需要使用阿里云OSS存储图片，配置以下参数：

```env
OSS_STATUS=1
OSS_ENDPOINT=your_endpoint
OSS_ACCESS_KEY_ID=your_access_key
OSS_ACCESS_KEY_SECRET=your_secret
OSS_BUCKET=your_bucket
```

## 开发指南

### 添加新功能

1. 在 `models/` 目录下创建数据模型
2. 在 `controllers/` 目录下创建控制器
3. 在 `routers/` 目录下注册路由
4. 在 `templates/` 目录下创建模板文件

### 代码规范

- 遵循 Go 语言官方代码规范
- 使用 `gofmt` 格式化代码
- 添加必要的注释

## 安全说明

- 所有敏感信息都通过环境变量配置
- 不要将 .env 文件提交到版本控制系统
- 生产环境建议使用强密码和HTTPS

## 贡献指南

欢迎提交 Issue 和 Pull Request！

## 许可证

MIT License

## 联系方式

如有问题，请提交 Issue 或联系项目维护者。
