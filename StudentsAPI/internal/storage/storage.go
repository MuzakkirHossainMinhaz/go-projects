package storage

import "StudentsAPI/internal/types"

type StudentStorage interface {
	CreateStudent(name string, email string, age int) (int, error)
	GetStudentByID(id int) (types.Student, error)
	UpdateStudent(student types.Student) error
	DeleteStudent(id int) error
}
