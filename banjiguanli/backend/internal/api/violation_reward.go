package api

import (
	"banjiguanli/backend/internal/model"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// ViolationRequest 违纪违规请求结构
type ViolationRequest struct {
	StudentID   uint   `json:"student_id" binding:"required"`
	Type        string `json:"type" binding:"required,min=2,max=50"`
	Description string `json:"description" binding:"required"`
	Date        string `json:"date" binding:"required"`
}

// RewardRequest 嘉奖请求结构
type RewardRequest struct {
	StudentID   uint   `json:"student_id" binding:"required"`
	Type        string `json:"type" binding:"required,min=2,max=50"`
	Description string `json:"description" binding:"required"`
	Date        string `json:"date" binding:"required"`
}

// GetViolations 获取违纪记录列表
func GetViolations(c *gin.Context) {
	var violations []model.Violation
	result := model.DB.Preload("Student").Preload("Student.User").Order("date desc").Find(&violations)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取违纪记录失败"})
		return
	}

	c.JSON(http.StatusOK, violations)
}

// GetStudentViolations 获取学生违纪记录
func GetStudentViolations(c *gin.Context) {
	studentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生 ID"})
		return
	}

	var violations []model.Violation
	result := model.DB.Preload("Student").Preload("Student.User").Where("student_id = ?", uint(studentID)).Order("date desc").Find(&violations)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取学生违纪记录失败"})
		return
	}

	c.JSON(http.StatusOK, violations)
}

// CreateViolation 创建违纪记录
func CreateViolation(c *gin.Context) {
	var req ViolationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析日期
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的日期格式"})
		return
	}

	// 获取当前用户 ID
	userID, _ := c.Get("userID")

	// 创建违纪记录
	violation := model.Violation{
		StudentID:   req.StudentID,
		Type:        req.Type,
		Description: req.Description,
		Date:        date,
		CreatedBy:   userID.(uint),
	}

	if result := model.DB.Create(&violation); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建违纪记录失败"})
		return
	}

	c.JSON(http.StatusCreated, violation)
}

// GetRewards 获取嘉奖记录列表
func GetRewards(c *gin.Context) {
	var rewards []model.Reward
	result := model.DB.Preload("Student").Preload("Student.User").Order("date desc").Find(&rewards)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取嘉奖记录失败"})
		return
	}

	c.JSON(http.StatusOK, rewards)
}

// GetStudentRewards 获取学生嘉奖记录
func GetStudentRewards(c *gin.Context) {
	studentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生 ID"})
		return
	}

	var rewards []model.Reward
	result := model.DB.Preload("Student").Preload("Student.User").Where("student_id = ?", uint(studentID)).Order("date desc").Find(&rewards)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取学生嘉奖记录失败"})
		return
	}

	c.JSON(http.StatusOK, rewards)
}

// CreateReward 创建嘉奖记录
func CreateReward(c *gin.Context) {
	var req RewardRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析日期
	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的日期格式"})
		return
	}

	// 获取当前用户 ID
	userID, _ := c.Get("userID")

	// 创建嘉奖记录
	reward := model.Reward{
		StudentID:   req.StudentID,
		Type:        req.Type,
		Description: req.Description,
		Date:        date,
		CreatedBy:   userID.(uint),
	}

	if result := model.DB.Create(&reward); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建嘉奖记录失败"})
		return
	}

	c.JSON(http.StatusCreated, reward)
}