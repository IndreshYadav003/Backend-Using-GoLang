package main
import (
	"log"
	"backendgo/controller"
	"github.com/gin-gonic/gin"
)
func main() {
	// Create Gin router
	r := gin.Default()
	// Basic APIs
	r.GET("/hello", controller.Hello)
	r.GET("/goodbye", controller.Goodbye)
	// Student CRUD APIs
	r.GET("/students", controller.GetStudents)
	r.GET("/students/age", controller.GetStudentByAge)
	r.GET("/students/:id", controller.GetStudentByID)
	r.POST("/students", controller.PostStudent)
	r.PATCH("/students/:id", controller.UpdateStudent)
	r.PUT("/students/:id", controller.UpdateStudentByID)
	r.DELETE("/students/:id", controller.DeleteStudent)
	// Start server
	log.Println("Server running on port 8084")
	if err := r.Run(":8084"); err != nil {
		log.Fatal(err)
	}
}
