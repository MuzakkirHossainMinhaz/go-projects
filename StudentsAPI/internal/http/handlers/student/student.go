package student

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"StudentsAPI/internal/storage"
	"StudentsAPI/internal/types"
	"StudentsAPI/internal/utils/response"

	"github.com/go-playground/validator/v10"
)

func Create(storage storage.StudentStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Creating New Student")

		student, ok := decodeStudent(w, r)
		if !ok {
			return
		}
		if !validateStudent(w, student) {
			return
		}

		id, err := storage.CreateStudent(student)
		if err != nil {
			writeStorageError(w, "Error creating student in storage", err)
			return
		}

		student.ID = id
		writeJSON(w, http.StatusCreated, response.Response{
			Status:  response.StatusSuccess,
			Message: "Student created successfully",
			Data:    student,
		})
	}
}

func GetAll(storage storage.StudentStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		students, err := storage.GetAllStudents()
		if err != nil {
			slog.Error("Error retrieving students from storage", slog.String("error", err.Error()))
			writeJSON(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		writeJSON(w, http.StatusOK, response.Response{
			Status:  response.StatusSuccess,
			Message: "Students retrieved successfully",
			Data:    students,
		})
	}
}

func GetById(storage storage.StudentStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := studentID(w, r)
		if !ok {
			return
		}

		student, err := storage.GetStudentByID(id)
		if err != nil {
			writeStorageError(w, "Error retrieving student from storage", err)
			return
		}

		writeJSON(w, http.StatusOK, response.Response{
			Status:  response.StatusSuccess,
			Message: "Student retrieved successfully",
			Data:    student,
		})
	}
}

func UpdateById(storage storage.StudentStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := studentID(w, r)
		if !ok {
			return
		}

		student, err := storage.GetStudentByID(id)
		if err != nil {
			writeStorageError(w, "Error retrieving student from storage", err)
			return
		}

		var update types.StudentUpdate
		if !decodeJSON(w, r, &update) {
			return
		}
		if update.Name != nil {
			student.Name = *update.Name
		}
		if update.Email != nil {
			student.Email = *update.Email
		}
		if update.Age != nil {
			student.Age = *update.Age
		}
		if !validateStudent(w, student) {
			return
		}

		if err := storage.UpdateStudent(student); err != nil {
			writeStorageError(w, "Error updating student in storage", err)
			return
		}

		writeJSON(w, http.StatusOK, response.Response{
			Status:  response.StatusSuccess,
			Message: "Student updated successfully",
			Data:    student,
		})
	}
}

func DeleteById(storage storage.StudentStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := studentID(w, r)
		if !ok {
			return
		}

		if err := storage.DeleteStudent(id); err != nil {
			writeStorageError(w, "Error deleting student from storage", err)
			return
		}

		writeJSON(w, http.StatusOK, response.Response{
			Status:  response.StatusSuccess,
			Message: "Student deleted successfully",
		})
	}
}

func studentID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		writeJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("student id must be a positive integer")))
		return 0, false
	}
	return id, true
}

func decodeStudent(w http.ResponseWriter, r *http.Request) (types.Student, bool) {
	var student types.Student
	if !decodeJSON(w, r, &student) {
		return student, false
	}
	return student, true
}

func decodeJSON(w http.ResponseWriter, r *http.Request, destination interface{}) bool {
	err := json.NewDecoder(r.Body).Decode(destination)
	if errors.Is(err, io.EOF) {
		writeJSON(w, http.StatusBadRequest, response.GeneralError(errors.New("request body is empty")))
		return false
	}
	if err != nil {
		slog.Error("Error decoding request body", slog.String("error", err.Error()))
		writeJSON(w, http.StatusBadRequest, response.GeneralError(err))
		return false
	}
	return true
}

func validateStudent(w http.ResponseWriter, student types.Student) bool {
	if err := validator.New().Struct(student); err != nil {
		var validationErrors validator.ValidationErrors
		if errors.As(err, &validationErrors) {
			writeJSON(w, http.StatusBadRequest, response.ValidationError(validationErrors))
			return false
		}
		slog.Error("Error validating student", slog.String("error", err.Error()))
		writeJSON(w, http.StatusInternalServerError, response.GeneralError(err))
		return false
	}
	return true
}

func writeStorageError(w http.ResponseWriter, message string, err error) {
	if errors.Is(err, storage.ErrDuplicateEmail) {
		writeJSON(w, http.StatusConflict, response.GeneralError(errors.New("student email already exists")))
		return
	}
	if errors.Is(err, storage.ErrStudentNotFound) {
		writeJSON(w, http.StatusNotFound, response.GeneralError(storage.ErrStudentNotFound))
		return
	}
	slog.Error(message, slog.String("error", err.Error()))
	writeJSON(w, http.StatusInternalServerError, response.GeneralError(err))
}

func writeJSON(w http.ResponseWriter, statusCode int, data interface{}) {
	if err := response.WriteJson(w, statusCode, data); err != nil {
		slog.Error("Error writing JSON response", slog.String("error", err.Error()))
	}
}
