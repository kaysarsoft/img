package api

import (
	"banjiguanli/backend/internal/middleware"

	"github.com/gin-gonic/gin"
)

// SetupRoutes 设置 API 路由
func SetupRoutes(router *gin.Engine) {
	// API 分组
	api := router.Group("/api")

	// 公开路由
	public := api.Group("/")
	{
		// 认证路由
		public.POST("/auth/register", Register)
		public.POST("/auth/login", Login)
	}

	// 需要认证的路由
	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())
	{
		// 用户相关
		protected.GET("/me", Me)

		// 学生信息管理
		protected.GET("/students", middleware.RoleMiddleware("admin", "teacher"), GetStudents)
		protected.GET("/students/:id", middleware.RoleMiddleware("admin", "teacher"), GetStudent)
		protected.POST("/students", middleware.RoleMiddleware("admin", "teacher"), CreateStudent)
		protected.PUT("/students/:id", middleware.RoleMiddleware("admin", "teacher"), UpdateStudent)
		protected.DELETE("/students/:id", middleware.RoleMiddleware("admin", "teacher"), DeleteStudent)
		protected.POST("/students/import", middleware.RoleMiddleware("admin", "teacher"), ImportStudents)

		// 班级座位表
		protected.GET("/seats/class/:classId", middleware.RoleMiddleware("admin", "teacher", "student"), GetClassSeats)
		protected.POST("/seats/generate", middleware.RoleMiddleware("admin", "teacher"), GenerateSeats)
		protected.PUT("/seats/:id", middleware.RoleMiddleware("admin", "teacher"), UpdateSeat)

		// 违纪违规管理
		protected.GET("/violations", middleware.RoleMiddleware("admin", "teacher"), GetViolations)
		protected.GET("/students/:id/violations", middleware.RoleMiddleware("admin", "teacher", "student"), GetStudentViolations)
		protected.POST("/violations", middleware.RoleMiddleware("admin", "teacher"), CreateViolation)

		// 嘉奖管理
		protected.GET("/rewards", middleware.RoleMiddleware("admin", "teacher"), GetRewards)
		protected.GET("/students/:id/rewards", middleware.RoleMiddleware("admin", "teacher", "student"), GetStudentRewards)
		protected.POST("/rewards", middleware.RoleMiddleware("admin", "teacher"), CreateReward)

		// 请假管理
		protected.GET("/leaves", middleware.RoleMiddleware("admin", "teacher"), GetLeaves)
		protected.GET("/students/:id/leaves", middleware.RoleMiddleware("admin", "teacher", "student"), GetStudentLeaves)
		protected.POST("/leaves", middleware.RoleMiddleware("admin", "teacher", "student"), CreateLeave)
		protected.PUT("/leaves/:id/approve", middleware.RoleMiddleware("admin", "teacher"), ApproveLeave)
	}
}