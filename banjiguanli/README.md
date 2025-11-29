# 班级管理系统

基于 Gin 和 Solidjs 开发的班级管理系统，包含学生信息管理、班级座位表、违纪违规管理、嘉奖管理和请假管理等功能。

## 技术栈

### 后端
- **语言**: Go 1.22
- **框架**: Gin 1.9.1
- **数据库**: SQLite
- **ORM**: GORM 1.25.1
- **认证**: JWT
- **Excel 处理**: excelize/v2

### 前端
- **语言**: TypeScript
- **框架**: Solidjs 1.8.15
- **构建工具**: Vite 5.4.8
- **UI 框架**: Tailwind CSS 3.4.14
- **路由**: @solidjs/router

## 功能特性

### 1. 用户管理
- 角色：管理员、老师、学生
- 注册、登录、注销
- 个人信息管理
- 权限控制

### 2. 学生信息管理
- 学生信息录入、编辑、删除
- Excel 导入学生信息
- 学生信息查询

### 3. 班级座位表
- 根据性别排座位
- 根据成绩排座位
- 根据优等生/学困生标签排座位
- 手动调整座位
- 座位表查看

### 4. 违纪违规管理
- 记录学生每天的违纪违规情况
- 违纪类型管理
- 违纪记录查询和统计
- 学生端查看个人违纪情况

### 5. 嘉奖管理
- 记录学生嘉奖情况
- 嘉奖类型管理
- 嘉奖记录查询和统计
- 学生端查看个人嘉奖情况

### 6. 请假管理
- 学生提交请假申请
- 老师审批请假
- 请假记录查询
- 学生端查看个人请假情况

## 项目结构

```
banjiguanli/
├── backend/                  # 后端代码
│   ├── cmd/
│   │   └── server/
│   │       └── main.go       # 入口文件
│   ├── internal/
│   │   ├── api/              # API 路由
│   │   ├── middleware/       # 中间件
│   │   ├── model/            # 数据库模型
│   │   ├── repository/       # 数据访问层
│   │   └── service/          # 业务逻辑层
│   ├── pkg/                  # 公共包
│   ├── config/               # 配置文件
│   ├── migrations/           # 数据库迁移
│   └── go.mod
├── frontend/                 # 前端代码
│   ├── src/
│   │   ├── components/       # 组件
│   │   ├── pages/            # 页面
│   │   ├── api/              # API 调用
│   │   ├── types/            # TypeScript 类型
│   │   ├── utils/            # 工具函数
│   │   ├── App.tsx           # 根组件
│   │   └── main.tsx          # 入口文件
│   ├── public/               # 静态资源
│   ├── vite.config.ts        # Vite 配置
│   ├── tailwind.config.js    # Tailwind 配置
│   └── package.json
└── README.md                 # 项目说明
```

## 快速开始

### 后端

1. 进入后端目录
```bash
cd backend
```

2. 安装依赖
```bash
go mod tidy
```

3. 复制环境变量文件
```bash
cp .env.example .env
```

4. 启动后端服务
```bash
go run cmd/server/main.go
```

### 前端

1. 进入前端目录
```bash
cd frontend
```

2. 安装依赖
```bash
npm install
```

3. 启动前端开发服务器
```bash
npm run dev
```

4. 访问 http://localhost:3000

## API 文档

### 认证相关
- `POST /api/auth/register` - 注册
- `POST /api/auth/login` - 登录
- `GET /api/me` - 获取当前用户信息

### 学生信息管理
- `GET /api/students` - 获取学生列表
- `GET /api/students/:id` - 获取单个学生信息
- `POST /api/students` - 创建学生信息
- `PUT /api/students/:id` - 更新学生信息
- `DELETE /api/students/:id` - 删除学生信息
- `POST /api/students/import` - Excel 导入学生信息

### 班级座位表
- `GET /api/seats/class/:classId` - 获取班级座位表
- `POST /api/seats/generate` - 生成座位表
- `PUT /api/seats/:id` - 更新座位

### 违纪违规管理
- `GET /api/violations` - 获取违纪记录列表
- `GET /api/students/:id/violations` - 获取学生违纪记录
- `POST /api/violations` - 创建违纪记录

### 嘉奖管理
- `GET /api/rewards` - 获取嘉奖记录列表
- `GET /api/students/:id/rewards` - 获取学生嘉奖记录
- `POST /api/rewards` - 创建嘉奖记录

### 请假管理
- `GET /api/leaves` - 获取请假记录列表
- `GET /api/students/:id/leaves` - 获取学生请假记录
- `POST /api/leaves` - 创建请假申请
- `PUT /api/leaves/:id/approve` - 审批请假申请

## 许可证

MIT
