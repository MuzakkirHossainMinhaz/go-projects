package storage

import "StudentsAPI/internal/types"

type StudentStorage interface {
	CreateStudent(student types.Student) (int64, error)
	GetAllStudents() ([]types.Student, error)
	GetStudentByID(id int64) (types.Student, error)
	UpdateStudent(student types.Student) error
	DeleteStudent(id int64) error
}
