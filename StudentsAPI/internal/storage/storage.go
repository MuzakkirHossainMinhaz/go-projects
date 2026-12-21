package storage

type StudentStorage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	// GetStudentByID(id int64) (types.Student, error)
	// UpdateStudent(student types.Student) error
	// DeleteStudent(id int64) error
}
