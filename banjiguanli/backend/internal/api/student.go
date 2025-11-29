package api

import (
	"banjiguanli/backend/internal/model"
	"fmt"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/xuri/excelize/v2"
)

// StudentRequest 学生信息请求结构
type StudentRequest struct {
	Name         string  `json:"name" binding:"required,min=2,max=50"`
	Gender       string  `json:"gender" binding:"oneof=男 女"`
	Birthday     string  `json:"birthday"`
	ClassID      uint    `json:"class_id" binding:"required"`
	Score        float64 `json:"score"`
	IsExcellent  bool    `json:"is_excellent"`
	IsStruggling bool    `json:"is_struggling"`
}

// GetStudents 获取学生列表
func GetStudents(c *gin.Context) {
	var students []model.Student
	result := model.DB.Preload("Class").Preload("User").Find(&students)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取学生列表失败"})
		return
	}

	c.JSON(http.StatusOK, students)
}

// GetStudent 获取单个学生信息
func GetStudent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生 ID"})
		return
	}

	var student model.Student
	result := model.DB.Preload("Class").Preload("User").First(&student, uint(id))
	if result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学生不存在"})
		return
	}

	c.JSON(http.StatusOK, student)
}

// CreateStudent 创建学生信息
func CreateStudent(c *gin.Context) {
	var req StudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 创建学生
	student := model.Student{
		Name:         req.Name,
		Gender:       req.Gender,
		ClassID:      req.ClassID,
		Score:        req.Score,
		IsExcellent:  req.IsExcellent,
		IsStruggling: req.IsStruggling,
	}

	if result := model.DB.Create(&student); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "创建学生失败"})
		return
	}

	c.JSON(http.StatusCreated, student)
}

// UpdateStudent 更新学生信息
func UpdateStudent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生 ID"})
		return
	}

	var req StudentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 查找学生
	var student model.Student
	if result := model.DB.First(&student, uint(id)); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学生不存在"})
		return
	}

	// 更新学生信息
	student.Name = req.Name
	student.Gender = req.Gender
	student.ClassID = req.ClassID
	student.Score = req.Score
	student.IsExcellent = req.IsExcellent
	student.IsStruggling = req.IsStruggling

	if result := model.DB.Save(&student); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新学生失败"})
		return
	}

	c.JSON(http.StatusOK, student)
}

// DeleteStudent 删除学生信息
func DeleteStudent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的学生 ID"})
		return
	}

	// 查找学生
	var student model.Student
	if result := model.DB.First(&student, uint(id)); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "学生不存在"})
		return
	}

	// 删除学生
	if result := model.DB.Delete(&student); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除学生失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "删除学生成功"})
}

// ImportStudents 导入学生信息（Excel）
func ImportStudents(c *gin.Context) {
	// 从请求中获取文件
	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "未提供文件"})
		return
	}

	// 打开 Excel 文件
	xlsx, err := excelize.OpenFile(file.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "打开文件失败"})
		return
	}
	defer xlsx.Close()

	// 获取第一个工作表
	sheetName := xlsx.GetSheetName(0)
	rows, err := xlsx.GetRows(sheetName)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "读取文件失败"})
		return
	}

	// 跳过表头
	for i, row := range rows {
		if i == 0 {
			continue
		}

		// 解析行数据
		if len(row) < 5 {
			continue
		}

		name := row[0]
		gender := row[1]
		classID, _ := strconv.ParseUint(row[2], 10, 32)
		score, _ := strconv.ParseFloat(row[3], 64)
		isExcellent, _ := strconv.ParseBool(row[4])
		isStruggling, _ := strconv.ParseBool(row[5])

		// 创建学生
		student := model.Student{
			Name:         name,
			Gender:       gender,
			ClassID:      uint(classID),
			Score:        score,
			IsExcellent:  isExcellent,
			IsStruggling: isStruggling,
		}

		if result := model.DB.Create(&student); result.Error != nil {
			fmt.Printf("创建学生失败: %v\n", result.Error)
		}
	}

	c.JSON(http.StatusOK, gin.H{"message": "导入学生成功"})
}