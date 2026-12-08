package controller

import (
	"b3/services"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func Hello(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello from Student API",
	})
}

func Goodbye(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Goodbye",
	})
}

func GetStudents(c *gin.Context) {
	students := services.GetAllStudents()

	c.JSON(http.StatusOK, gin.H{
		"totalStudents": len(students),
		"students":      students,
	})
}

func GetStudentByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	student, err := services.GetStudentByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, student)
}

func GetStudentByAge(c *gin.Context) {
	age, err := strconv.Atoi(c.Query("age"))
	if err != nil || age <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid age"})
		return
	}

	students := services.GetStudentsByAge(age)

	c.JSON(http.StatusOK, gin.H{
		"totalStudents": len(students),
		"students":      students,
	})
}

func PostStudent(c *gin.Context) {
	var student services.Student

	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON data"})
		return
	}

	createdStudent := services.CreateStudent(student)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Student created successfully",
		"student": createdStudent,
	})
}

func UpdateStudent(c *gin.Context) {
	updateStudent(c)
}

func UpdateStudentByID(c *gin.Context) {
	updateStudent(c)
}

func updateStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	var student services.Student

	if err := c.ShouldBindJSON(&student); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid JSON data"})
		return
	}

	updatedStudent, err := services.UpdateStudent(id, student)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Student updated successfully",
		"student": updatedStudent,
	})
}

func DeleteStudent(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	if err := services.DeleteStudent(id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Student deleted successfully",
	})
}
