package auth_handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator"
	"github.com/waves2k/docvault/internal/service"
	"github.com/waves2k/docvault/internal/utils/response"
)

func Register(auth *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// validate request data
		var request service.RegisterRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			if errors.Is(err, io.EOF) {
				response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid request data")))
				return
			}

			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		if err := validator.New().Struct(request); err != nil {
			validatieErrors := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidateError(validatieErrors))
			return
		}
		// create a new user
		result, err := auth.Register(r.Context(), request)
		if err != nil {
			if errors.Is(err, service.ErrUserAlreadyExists) {
				response.WriteJson(w, http.StatusConflict, response.GeneralError(err))
				return
			}
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
		}
		// log a successfuly creation
		slog.Info("user was created succesfully", slog.String("userId", fmt.Sprint(result.Id)))
		response.WriteJson(w, http.StatusCreated, result)
	}
}

func Login(auth *service.AuthService) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var request service.LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
			if errors.Is(err, io.EOF) {
				response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid request data")))
				return
			}
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		result, err := auth.Login(r.Context(), request)
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}
		// log a successfuly creation
		slog.Info("user logged in succesfully", slog.String("userId", fmt.Sprint(result.Id)))
		response.WriteJson(w, http.StatusOK, result)
	}
}
