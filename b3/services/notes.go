package services

import (
	"errors"
	"sync"
)

type Student struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Email   string `json:"email"`
	Phone   string `json:"phone"`
	Subject string `json:"subject"`
	Marks   int    `json:"marks"`
}

// Temporary in-memory student data
var students = []Student{
	{ID: 1, Name: "Rahul", Age: 22, Email: "rahul@gmail.com", Phone: "9876543210", Subject: "Go", Marks: 85},
	{ID: 2, Name: "Amit", Age: 23, Email: "amit@gmail.com", Phone: "9876543211", Subject: "Java", Marks: 90},
	{ID: 3, Name: "Priya", Age: 21, Email: "priya@gmail.com", Phone: "9876543212", Subject: "Python", Marks: 88},
	{ID: 4, Name: "Neha", Age: 24, Email: "neha@gmail.com", Phone: "9876543213", Subject: "SQL", Marks: 92},
	{ID: 5, Name: "Ravi", Age: 22, Email: "ravi@gmail.com", Phone: "9876543214", Subject: "React", Marks: 80},
}

var studentsMu sync.RWMutex

func GetAllStudents() []Student {
	studentsMu.RLock()
	defer studentsMu.RUnlock()

	result := make([]Student, len(students))
	copy(result, students)
	return result
}

func GetStudentByID(id int) (Student, error) {
	studentsMu.RLock()
	defer studentsMu.RUnlock()

	for _, student := range students {
		if student.ID == id {
			return student, nil
		}
	}

	return Student{}, errors.New("student not found")
}

func GetStudentsByAge(age int) []Student {
	studentsMu.RLock()
	defer studentsMu.RUnlock()

	var result []Student

	for _, student := range students {
		if student.Age == age {
			result = append(result, student)
		}
	}

	copyOfResult := make([]Student, len(result))
	copy(copyOfResult, result)
	return copyOfResult
}

func CreateStudent(student Student) Student {
	studentsMu.Lock()
	defer studentsMu.Unlock()

	maxID := 0

	for _, existing := range students {
		if existing.ID > maxID {
			maxID = existing.ID
		}
	}

	student.ID = maxID + 1
	students = append(students, student)

	return student
}

func UpdateStudent(id int, updated Student) (Student, error) {
	studentsMu.Lock()
	defer studentsMu.Unlock()

	for i, student := range students {
		if student.ID == id {
			updated.ID = id
			students[i] = updated
			return updated, nil
		}
	}

	return Student{}, errors.New("student not found")
}

func DeleteStudent(id int) error {
	studentsMu.Lock()
	defer studentsMu.Unlock()

	for i, student := range students {
		if student.ID == id {
			students = append(students[:i], students[i+1:]...)
			return nil
		}
	}

	return errors.New("student not found")
}
