package main

import (//
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

// User model
type Students struct {
	ID      int    `json:"id" `
	Name    string `json :"name"`
	Age     int    `json:"age"`
	Email   string `json :"email"`
	Phone   string `json :"phone"`
	Subject string `json :"subject"`
	Marks   int    `json :"marks"`
}

// Temporary database if we add new students data that show here in this array
var students = []Students{
	{ID: 1, Name: "Indresh", Age: 30, Email: "indresh@example.com", Phone: "1234567890", Subject: "Mathematics", Marks: 85},
	{ID: 2, Name: "Amit", Age: 33, Email: "amit@example.com", Phone: "0987654321", Subject: "Science", Marks: 90},
	{ID: 3, Name: "Ram", Age: 25, Email: "ram@example.com", Phone: "1234567890", Subject: "Math", Marks: 85},
	{ID: 4, Name: "Monu", Age: 45, Email: "monu@example.com", Phone: "1234567890", Subject: "English", Marks: 85},
	{ID: 5, Name: "Vivek", Age: 33, Email: "vivek@example.com", Phone: "1234567890", Subject: "hindi", Marks: 85},
}

func main() {
	r := gin.Default()
	r.GET("/hello", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Hello, World! what are you are doing now ",
		})
	})
	r.GET("/goodbye", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "Goodbye, World! what are you are doing now ",
		})
	})
	// get all students data now by calling this api
	r.GET("/students", getStudents)
	r.GET("/students/:id", getStudentByID)
	r.GET("/students/age", getStudentByAge)
	r.DELETE("/students/:id", deleteStudent)
	r.POST("/students", postStudent)
	r.PATCH("/students/:id", updateStudent)
	r.PUT("/students/:id", updateStudentbyID)
	r.Run(":8084")
}
func getStudents(c *gin.Context) {
	c.JSON(http.StatusOK, students)
}
func getStudentByID(c *gin.Context) {
	id := c.Param("id")
	for _, student := range students {
		if strconv.Itoa(student.ID) == id {
			c.JSON(http.StatusOK, student)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "Student not found"})
}
func getStudentByAge(c *gin.Context) {
	ageParam := c.Query("age")
	age, err := strconv.Atoi(ageParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid age parameter"})
		return
	}
	var filteredStudents []Students
	for _, student := range students {
		if student.Age == age {
			filteredStudents = append(filteredStudents, student)
		}
	}
	c.JSON(http.StatusOK, filteredStudents)
}
func deleteStudent(c *gin.Context) {
	id := c.Param("id")
	for i, student := range students {
		if strconv.Itoa(student.ID) == id {
			students = append(students[:i], students[i+1:]...)
			c.JSON(http.StatusOK, gin.H{"message": "Student deleted successfully"})
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "Student not found"})
}

/*
func postStudent(c *gin.Context) {
	var newStudents Students
	if err := c.ShouldBindJSON(&newStudents); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	students = append(students, newStudents)
	c.JSON(http.StatusCreated, newStudents)
} */
func postStudent(c *gin.Context) {

	var newStudent Students

	// Read JSON data from Postman
	if err := c.ShouldBindJSON(&newStudent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Automatically generate new ID
	newStudent.ID = len(students) + 1

	for _, student := range students {
		if student.ID >= newStudent.ID {
			newStudent.ID = student.ID + 1
		}
	}

	// Add new student to temporary database
	students = append(students, newStudent)
	// Print updated array in terminal
	// fmt.Println("Updated Students Array:")
	// fmt.Printf("%+v\n", students)
	// Return updated array
	c.JSON(http.StatusCreated, gin.H{
		"message": "Student added successfully",
		//	"totalStudents": len(students),
		"student": newStudent,
		//	"allStudents":   students,
	})
}
func updateStudent(c *gin.Context) {
	id := c.Param("id")
	var updatedStudent Students
	if err := c.ShouldBindJSON(&updatedStudent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i, student := range students {
		if strconv.Itoa(student.ID) == id {
			students[i] = updatedStudent
			c.JSON(http.StatusOK, updatedStudent)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "Student not found"})
}
func updateStudentbyID(c *gin.Context) {
	id := c.Param("id")
	var updatedStudent Students
	if err := c.ShouldBindJSON(&updatedStudent); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	for i, student := range students {
		if strconv.Itoa(student.ID) == id {
			students[i] = updatedStudent
			c.JSON(http.StatusOK, updatedStudent)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"message": "Student not found"})
}
