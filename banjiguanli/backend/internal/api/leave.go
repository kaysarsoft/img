package api

import (
	"banjiguanli/backend/internal/model"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// LeaveRequest 请假请求结构
type LeaveRequest struct {
	StudentID string `json:"student_id" binding:"required"`
	StartDate string `json:"start_date" binding:"required"`
	EndDate   string `json:"end_date" binding:"required"`
	Reason    string `json:"reason" binding:"required"`
}

// ApproveLeaveRequest 审批请假请求结构
type ApproveLeaveRequest struct {
	Status string `json:"status" binding:"required,oneof=approved rejected"`
}

// GetLeaves 获取请假记录列表
func GetLeaves(c *gin.Context) {
	var leaves []model.Leave
	result := model.DB.Preload("Student").Preload("Student.User").Preload("ApprovedByUser").Order("created_at desc").Find(&leaves)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取请假记录失败"})
		return
	}

	c.JSON(http.StatusOK, leaves)
}

// GetStudentLeaves 获取学生请假记录
func GetStudentLeaves(c *gin.Context) {
	studentID, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生 ID"})
		return
	}

	var leaves []model.Leave
	result := model.DB.Preload("Student").Preload("Student.User").Preload("ApprovedByUser").Where("student_id = ?", uint(studentID)).Order("created_at desc").Find(&leaves)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取学生请假记录失败"})
		return
	}

	c.JSON(http.StatusOK, leaves)
}

// CreateLeave 创建请假申请
func CreateLeave(c *gin.Context) {
	var req LeaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 解析日期
	startDate, err := time.Parse("2006-01-02", req.StartDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的开始日期格式"})
		return
	}

	endDate, err := time.Parse("2006-01-02", req.EndDate)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的结束日期格式"})
		return
	}

	if endDate.Before(startDate) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "结束日期不能早于开始日期"})
		return
	}

	// 解析学生 ID
	studentID, err := strconv.ParseUint(req.StudentID, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生 ID"})
		return
	}

	// 创建请假申请
	leave := model.Leave{
		StudentID: uint(studentID),
		StartDate: startDate,
		EndDate:   endDate,
		Reason:    req.Reason,
		Status:    model.LeaveStatusPending,
	}

	if result := model.DB.Create(&leave); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建请假申请失败"})
		return
	}

	c.JSON(http.StatusCreated, leave)
}

// ApproveLeave 审批请假申请
func ApproveLeave(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的请假 ID"})
		return
	}

	var req ApproveLeaveRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找请假申请
	var leave model.Leave
	if result := model.DB.First(&leave, uint(id)); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "请假申请不存在"})
		return
	}

	// 获取当前用户 ID
	userID, _ := c.Get("userID")

	// 更新请假状态
	leave.Status = req.Status
	leave.ApprovedBy = userID.(uint)

	if result := model.DB.Save(&leave); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新请假状态失败"})
		return
	}

	c.JSON(http.StatusOK, leave)
}