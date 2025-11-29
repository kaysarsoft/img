package model

import (
	"time"

	"gorm.io/gorm"
)

// 用户角色
const (
	RoleAdmin   = "admin"
	RoleTeacher = "teacher"
	RoleStudent = "student"
)

// 请假状态
const (
	LeaveStatusPending  = "pending"
	LeaveStatusApproved = "approved"
	LeaveStatusRejected = "rejected"
)

// User 用户模型
type User struct {
	gorm.Model
	Username string `gorm:"uniqueIndex;size:50;not null"`
	Password string `gorm:"size:100;not null"`
	Email    string `gorm:"uniqueIndex;size:100"`
	Role     string `gorm:"size:20;not null"`
	Name     string `gorm:"size:50;not null"`
	ClassID  uint
}

// Class 班级模型
type Class struct {
	gorm.Model
	Name      string `gorm:"size:50;not null"`
	Grade     string `gorm:"size:20;not null"`
	TeacherID uint
	Teacher   User `gorm:"foreignKey:TeacherID"`
}

// Student 学生模型
type Student struct {
	gorm.Model
	UserID        uint
	User          User `gorm:"foreignKey:UserID"`
	Name          string `gorm:"size:50;not null"`
	Gender        string `gorm:"size:10"`
	Birthday      time.Time
	ClassID       uint
	Class         Class `gorm:"foreignKey:ClassID"`
	Score         float64
	IsExcellent   bool `gorm:"default:false"`
	IsStruggling  bool `gorm:"default:false"`
}

// Seat 座位模型
type Seat struct {
	gorm.Model
	ClassID   uint
	Class     Class `gorm:"foreignKey:ClassID"`
	StudentID uint
	Student   Student `gorm:"foreignKey:StudentID"`
	Row       int `gorm:"not null"`
	Column    int `gorm:"not null"`
	Semester  string `gorm:"size:20;not null"`
}

// Violation 违纪违规模型
type Violation struct {
	gorm.Model
	StudentID   uint
	Student     Student `gorm:"foreignKey:StudentID"`
	Type        string `gorm:"size:50;not null"`
	Description string `gorm:"type:text"`
	Date        time.Time `gorm:"not null"`
	CreatedBy   uint
	CreatedByUser User `gorm:"foreignKey:CreatedBy"`
}

// Reward 嘉奖模型
type Reward struct {
	gorm.Model
	StudentID   uint
	Student     Student `gorm:"foreignKey:StudentID"`
	Type        string `gorm:"size:50;not null"`
	Description string `gorm:"type:text"`
	Date        time.Time `gorm:"not null"`
	CreatedBy   uint
	CreatedByUser User `gorm:"foreignKey:CreatedBy"`
}

// Leave 请假模型
type Leave struct {
	gorm.Model
	StudentID   uint
	Student     Student `gorm:"foreignKey:StudentID"`
	StartDate   time.Time `gorm:"not null"`
	EndDate     time.Time `gorm:"not null"`
	Reason      string `gorm:"type:text"`
	Status      string `gorm:"size:20;not null;default:pending"`
	ApprovedBy  uint
	ApprovedByUser User `gorm:"foreignKey:ApprovedBy"`
}

// ViolationType 违纪类型模型
type ViolationType struct {
	gorm.Model
	Name        string `gorm:"size:50;not null"`
	Description string `gorm:"type:text"`
}

// RewardType 嘉奖类型模型
type RewardType struct {
	gorm.Model
	Name        string `gorm:"size:50;not null"`
	Description string `gorm:"type:text"`
}