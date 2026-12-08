package services

import "testing"

func resetStudents() {
	studentsMu.Lock()
	students = []Student{
		{ID: 1, Name: "Rahul", Age: 22, Email: "rahul@gmail.com", Phone: "9876543210", Subject: "Go", Marks: 85},
		{ID: 2, Name: "Amit", Age: 23, Email: "amit@gmail.com", Phone: "9876543211", Subject: "Java", Marks: 90},
	}
	studentsMu.Unlock()
}

func TestGetAllStudentsReturnsCopy(t *testing.T) {
	resetStudents()

	all := GetAllStudents()
	all[0].Name = "Changed"

	student, err := GetStudentByID(1)
	if err != nil {
		t.Fatal(err)
	}
	if student.Name != "Rahul" {
		t.Fatalf("GetAllStudents exposed internal state: got name %q", student.Name)
	}
}

func TestCreateUpdateAndDeleteStudent(t *testing.T) {
	resetStudents()

	created := CreateStudent(Student{Name: "Test"})
	if created.ID != 3 {
		t.Fatalf("CreateStudent ID = %d, want 3", created.ID)
	}

	updated, err := UpdateStudent(created.ID, Student{Name: "Updated", Age: 30})
	if err != nil {
		t.Fatal(err)
	}
	if updated.ID != created.ID || updated.Name != "Updated" {
		t.Fatalf("unexpected updated student: %+v", updated)
	}

	if err := DeleteStudent(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := GetStudentByID(created.ID); err == nil {
		t.Fatal("deleted student is still accessible")
	}
}
