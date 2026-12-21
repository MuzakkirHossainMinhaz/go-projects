package student

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"

	"StudentsAPI/internal/storage"
	"StudentsAPI/internal/types"
	"StudentsAPI/internal/utils/response"

	"github.com/go-playground/validator/v10"
)

func New(storage storage.StudentStorage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("Creating New Student")

		var student types.Student
		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(errors.New("request body is empty")))
			return
		}

		if err != nil {
			slog.Error("Error decoding request body", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		// request validation
		if err := validator.New().Struct(student); err != nil {
			slog.Error("Invalid student data", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(err.(validator.ValidationErrors)))
			return
		}

		// create student in storage
		id, err := storage.CreateStudent(student.Name, student.Email, student.Age)
		if err != nil {
			slog.Error("Error creating student in storage", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		slog.Info("Student created successfully,", slog.Int64("userId", id))
		student.ID = id
		response.WriteJson(w, http.StatusCreated, response.Response{
			Status:  response.StatusSuccess,
			Message: "Student created successfully",
			Data:    student,
		})
	}
}
