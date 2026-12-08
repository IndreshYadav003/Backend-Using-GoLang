package controller
import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

// Student model
type Students struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Subject string `json:"subject"`
	Marks   int    `json:"marks"`
}

// Temporary in-memory database
var students = []Students{
	{ID: 1, Name: "Indresh", Age: 30, Email: "indresh@example.com", Phone: "1234567890", Subject: "Mathematics", Marks: 85},
	{ID: 2, Name: "Amit", Age: 33, Email: "amit@example.com", Phone: "0987654321", Subject: "Science", Marks: 90},
	{ID: 3, Name: "Ram", Age: 25, Email: "ram@example.com", Phone: "1234567890", Subject: "Math", Marks: 85},
	{ID: 4, Name: "Monu", Age: 45, Email: "monu@example.com", Phone: "1234567890", Subject: "English", Marks: 85},
	{ID: 5, Name: "Vivek", Age: 33, Email: "vivek@example.com", Phone: "1234567890", Subject: "Hindi", Marks: 85},
}

// HELLO API
func Hello(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Hello, World! What are you doing now?",
	})
}

// GOODBYE API
func Goodbye(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"message": "Goodbye, World! What are you doing now?",
	})
}

// GET ALL STUDENTS
func GetStudents(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"totalStudents": len(students),
		"students":      students,
	})
}

// GET STUDENT BY ID
func GetStudentByID(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student ID",
		})
		return
	}
	for _, student := range students {
		if student.ID == id {
			c.JSON(http.StatusOK, student)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{
		"message": "Student not found",
	})
}

// GET STUDENTS BY AGE
func GetStudentByAge(c *gin.Context) {

	ageParam := c.Query("age")

	age, err := strconv.Atoi(ageParam)

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid age parameter",
		})
		return
	}
	var filteredStudents []Students
	for _, student := range students {
		if student.Age == age {
			filteredStudents = append(filteredStudents, student)
		}
	}
	c.JSON(http.StatusOK, gin.H{
		"totalStudents": len(filteredStudents),
		"students":      filteredStudents,
	})
}

// DELETE STUDENT
func DeleteStudent(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student ID",
		})
		return
	}

	for i, student := range students {

		if student.ID == id {

			students = append(students[:i], students[i+1:]...)

			c.JSON(http.StatusOK, gin.H{
				"message": "Student deleted successfully",
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "Student not found",
	})
}

// POST - ADD NEW STUDENT
func PostStudent(c *gin.Context) {

	var newStudent Students

	// Bind JSON request
	if err := c.ShouldBindJSON(&newStudent); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	// Generate next available ID
	newStudent.ID = 1

	for _, student := range students {

		if student.ID >= newStudent.ID {
			newStudent.ID = student.ID + 1
		}
	}

	// Add student to temporary database
	students = append(students, newStudent)

	// Return updated data
	c.JSON(http.StatusCreated, gin.H{
		"message":       "Student added successfully",
		"totalStudents": len(students),
		"student":       newStudent,
		"allStudents":   students,
	})
}

// PATCH - UPDATE STUDENT
func UpdateStudent(c *gin.Context) {

	UpdateStudentByID(c)
}

// PUT - UPDATE STUDENT
func UpdateStudentByID(c *gin.Context) {

	id, err := strconv.Atoi(c.Param("id"))

	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid student ID",
		})
		return
	}

	var updatedStudent Students

	if err := c.ShouldBindJSON(&updatedStudent); err != nil {

		c.JSON(http.StatusBadRequest, gin.H{
			"error": err.Error(),
		})
		return
	}

	for i, student := range students {

		if student.ID == id {

			// Keep the original ID
			updatedStudent.ID = id

			students[i] = updatedStudent

			c.JSON(http.StatusOK, gin.H{
				"message": "Student updated successfully",
				"student": updatedStudent,
			})
			return
		}
	}

	c.JSON(http.StatusNotFound, gin.H{
		"message": "Student not found",
	})
}
