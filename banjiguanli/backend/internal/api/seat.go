package api

import (
	"banjiguanli/backend/internal/model"
	"math/rand"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
)

// GenerateSeatsRequest 生成座位表请求结构
type GenerateSeatsRequest struct {
	ClassID  uint   `json:"class_id" binding:"required"`
	Semester string `json:"semester" binding:"required,min=2,max=20"`
	Method   string `json:"method" binding:"required,oneof=gender score excellent"`
}

// UpdateSeatRequest 更新座位请求结构
type UpdateSeatRequest struct {
	StudentID uint `json:"student_id" binding:"required"`
	Row       int  `json:"row" binding:"required,min=1"`
	Column    int  `json:"column" binding:"required,min=1"`
}

// GetClassSeats 获取班级座位表
func GetClassSeats(c *gin.Context) {
	classID, err := strconv.ParseUint(c.Param("classId"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的班级 ID"})
		return
	}

	semester := c.DefaultQuery("semester", "2025-2026-1")

	var seats []model.Seat
	result := model.DB.Preload("Student").Preload("Student.User").Where("class_id = ? AND semester = ?", uint(classID), semester).Order("row, column").Find(&seats)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取座位表失败"})
		return
	}

	c.JSON(http.StatusOK, seats)
}

// GenerateSeats 生成座位表
func GenerateSeats(c *gin.Context) {
	var req GenerateSeatsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// 获取班级学生
	var students []model.Student
	result := model.DB.Where("class_id = ?", req.ClassID).Find(&students)
	if result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "获取学生列表失败"})
		return
	}

	if len(students) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "班级中没有学生"})
		return
	}

	// 删除旧的座位表
	model.DB.Where("class_id = ? AND semester = ?", req.ClassID, req.Semester).Delete(&model.Seat{})

	// 根据不同方法生成座位
	var seats []model.Seat
	switch req.Method {
	case "gender":
		seats = generateSeatsByGender(students, req.ClassID, req.Semester)
	case "score":
		seats = generateSeatsByScore(students, req.ClassID, req.Semester)
	case "excellent":
		seats = generateSeatsByExcellent(students, req.ClassID, req.Semester)
	default:
		seats = generateSeatsByRandom(students, req.ClassID, req.Semester)
	}

	// 保存座位表
	if result := model.DB.Create(&seats); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成座位表失败"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "生成座位表成功", "seats": seats})
}

// UpdateSeat 更新座位
func UpdateSeat(c *gin.Context) {
	var req UpdateSeatRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的座位 ID"})
		return
	}

	// 查找座位
	var seat model.Seat
	if result := model.DB.First(&seat, uint(id)); result.Error != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "座位不存在"})
		return
	}

	// 更新座位
	seat.StudentID = req.StudentID
	seat.Row = req.Row
	seat.Column = req.Column

	if result := model.DB.Save(&seat); result.Error != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新座位失败"})
		return
	}

	c.JSON(http.StatusOK, seat)
}

// 按性别生成座位表
func generateSeatsByGender(students []model.Student, classID uint, semester string) []model.Seat {
	// 按性别分组
	var maleStudents, femaleStudents []model.Student
	for _, student := range students {
		if student.Gender == "男" {
			maleStudents = append(maleStudents, student)
		} else {
			femaleStudents = append(femaleStudents, student)
		}
	}

	// 打乱顺序
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(maleStudents), func(i, j int) { maleStudents[i], maleStudents[j] = maleStudents[j], maleStudents[i] })
	rand.Shuffle(len(femaleStudents), func(i, j int) { femaleStudents[i], femaleStudents[j] = femaleStudents[j], femaleStudents[i] })

	// 生成座位
	var seats []model.Seat
	row, col := 1, 1
	maxCol := 6

	// 交替排列男女学生
	maleIndex, femaleIndex := 0, 0
	for maleIndex < len(maleStudents) || femaleIndex < len(femaleStudents) {
		if maleIndex < len(maleStudents) {
			seats = append(seats, model.Seat{
				ClassID:   classID,
				StudentID: maleStudents[maleIndex].ID,
				Row:       row,
				Column:    col,
				Semester:  semester,
			})
			maleIndex++
			col++
		}

		if femaleIndex < len(femaleStudents) && col <= maxCol {
			seats = append(seats, model.Seat{
				ClassID:   classID,
				StudentID: femaleStudents[femaleIndex].ID,
				Row:       row,
				Column:    col,
				Semester:  semester,
			})
			femaleIndex++
			col++
		}

		if col > maxCol {
			row++
			col = 1
		}
	}

	return seats
}

// 按成绩生成座位表
func generateSeatsByScore(students []model.Student, classID uint, semester string) []model.Seat {
	// 按成绩排序
	for i := 0; i < len(students)-1; i++ {
		for j := 0; j < len(students)-i-1; j++ {
			if students[j].Score < students[j+1].Score {
				students[j], students[j+1] = students[j+1], students[j]
			}
		}
	}

	// 生成座位
	var seats []model.Seat
	row, col := 1, 1
	maxCol := 6

	for _, student := range students {
		seats = append(seats, model.Seat{
			ClassID:   classID,
			StudentID: student.ID,
			Row:       row,
			Column:    col,
			Semester:  semester,
		})

		col++
		if col > maxCol {
			row++
			col = 1
		}
	}

	return seats
}

// 按优学困生生成座位表
func generateSeatsByExcellent(students []model.Student, classID uint, semester string) []model.Seat {
	// 分组
	var excellentStudents, normalStudents, strugglingStudents []model.Student
	for _, student := range students {
		if student.IsExcellent {
			excellentStudents = append(excellentStudents, student)
		} else if student.IsStruggling {
			strugglingStudents = append(strugglingStudents, student)
		} else {
			normalStudents = append(normalStudents, student)
		}
	}

	// 打乱顺序
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(excellentStudents), func(i, j int) { excellentStudents[i], excellentStudents[j] = excellentStudents[j], excellentStudents[i] })
	rand.Shuffle(len(normalStudents), func(i, j int) { normalStudents[i], normalStudents[j] = normalStudents[j], normalStudents[i] })
	rand.Shuffle(len(strugglingStudents), func(i, j int) { strugglingStudents[i], strugglingStudents[j] = strugglingStudents[j], strugglingStudents[i] })

	// 生成座位（优学生和学困生搭配）
	var seats []model.Seat
	row, col := 1, 1
	maxCol := 6

	excelIndex, normalIndex, struggleIndex := 0, 0, 0
	for excelIndex < len(excellentStudents) || normalIndex < len(normalStudents) || struggleIndex < len(strugglingStudents) {
		// 优先安排优学生和学困生搭配
		if excelIndex < len(excellentStudents) {
			seats = append(seats, model.Seat{
				ClassID:   classID,
				StudentID: excellentStudents[excelIndex].ID,
				Row:       row,
				Column:    col,
				Semester:  semester,
			})
			excelIndex++
			col++
		}

		if struggleIndex < len(strugglingStudents) && col <= maxCol {
			seats = append(seats, model.Seat{
				ClassID:   classID,
				StudentID: strugglingStudents[struggleIndex].ID,
				Row:       row,
				Column:    col,
				Semester:  semester,
			})
			struggleIndex++
			col++
		}

		if normalIndex < len(normalStudents) && col <= maxCol {
			seats = append(seats, model.Seat{
				ClassID:   classID,
				StudentID: normalStudents[normalIndex].ID,
				Row:       row,
				Column:    col,
				Semester:  semester,
			})
			normalIndex++
			col++
		}

		if col > maxCol {
			row++
			col = 1
		}
	}

	return seats
}

// 随机生成座位表
func generateSeatsByRandom(students []model.Student, classID uint, semester string) []model.Seat {
	// 打乱顺序
	rand.Seed(time.Now().UnixNano())
	rand.Shuffle(len(students), func(i, j int) { students[i], students[j] = students[j], students[i] })

	// 生成座位
	var seats []model.Seat
	row, col := 1, 1
	maxCol := 6

	for _, student := range students {
		seats = append(seats, model.Seat{
			ClassID:   classID,
			StudentID: student.ID,
			Row:       row,
			Column:    col,
			Semester:  semester,
		})

		col++
		if col > maxCol {
			row++
			col = 1
		}
	}

	return seats
}