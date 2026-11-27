package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"unicode"

	"api-go/internal/model"
	"api-go/internal/repository"

	"github.com/go-chi/chi/v5"
	"golang.org/x/crypto/bcrypt"
)

var idPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,64}$`)

type UserHandler struct {
	repo *repository.UserRepository
}

func NewUserHandler(repo *repository.UserRepository) *UserHandler {
	return &UserHandler{repo: repo}
}

func (h *UserHandler) Routes(r chi.Router) {
	r.Get("/users", h.List)
	r.Post("/users", h.Create)
	r.Get("/users/{id}", h.Get)
	r.Put("/users/{id}", h.Update)
	r.Delete("/users/{id}", h.Delete)
}

// Create cadastra um usuário.
//
// @Summary      Cadastra um usuário
// @Description  A senha é gravada como hash e não volta na resposta.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        body  body      model.UserWrite  true  "Dados do usuário"
// @Success      201   {object}  model.User
// @Failure      400   {object}  model.ErrorResponse
// @Failure      409   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /users [post]
func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	body, err := decodeObject(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	name, err := requiredString(body, "name", 120)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	email, err := requiredEmail(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	password, err := requiredPassword(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	phone, _, err := optionalString(body, "phone", 30)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	username, _, err := optionalString(body, "username", 60)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	cpf, _, err := optionalCPF(body)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	role := "USER"
	if _, ok := body["role"]; ok {
		role, err = requiredString(body, "role", 40)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	status := "ACTIVE"
	if _, ok := body["status"]; ok {
		status, err = requiredString(body, "status", 40)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	mustChange := true
	if raw, ok := body["mustChangePassword"]; ok {
		mustChange, err = decodeBool(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "mustChangePassword must be true or false")
			return
		}
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create user")
		return
	}

	user, err := h.repo.Create(r.Context(), model.UserCreate{
		Name:               name,
		Email:              email,
		PasswordHash:       string(hash),
		Phone:              phone,
		Username:           username,
		Role:               role,
		Status:             status,
		MustChangePassword: mustChange,
		CPF:                cpf,
	})
	if err != nil {
		writeRepoError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, user)
}

// List lista os usuários.
//
// @Summary  Lista os usuários
// @Tags     users
// @Produce  json
// @Success  200  {array}   model.User
// @Failure  500  {object}  model.ErrorResponse
// @Router   /users [get]
func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	users, err := h.repo.List(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not list users")
		return
	}
	writeJSON(w, http.StatusOK, users)
}

// Get consulta um usuário pelo id.
//
// @Summary      Consulta um usuário
// @Tags         users
// @Produce      json
// @Param        id   path      string  true  "ID do usuário"
// @Success      200  {object}  model.User
// @Failure      400  {object}  model.ErrorResponse
// @Failure      404  {object}  model.ErrorResponse
// @Failure      500  {object}  model.ErrorResponse
// @Router       /users/{id} [get]
func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}

	user, err := h.repo.GetByID(r.Context(), id)
	if err != nil {
		writeRepoError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// Update edita os campos enviados de um usuário.
//
// @Summary      Edita um usuário
// @Description  Só os campos enviados são alterados. A senha só muda quando password vem no corpo.
// @Tags         users
// @Accept       json
// @Produce      json
// @Param        id    path      string          true  "ID do usuário"
// @Param        body  body      model.UserPatch true  "Campos a alterar"
// @Success      200   {object}  model.User
// @Failure      400   {object}  model.ErrorResponse
// @Failure      404   {object}  model.ErrorResponse
// @Failure      409   {object}  model.ErrorResponse
// @Failure      500   {object}  model.ErrorResponse
// @Router       /users/{id} [put]
func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}

	body, err := decodeObject(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if len(body) == 0 {
		writeError(w, http.StatusBadRequest, "no fields to update")
		return
	}

	var input model.UserUpdate
	if _, ok := body["name"]; ok {
		name, err := requiredString(body, "name", 120)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		input.Name = &name
	}
	if _, ok := body["email"]; ok {
		email, err := requiredEmail(body)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		input.Email = &email
	}
	if _, ok := body["password"]; ok {
		password, err := requiredPassword(body)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not update user")
			return
		}
		hashed := string(hash)
		input.PasswordHash = &hashed
	}
	if _, ok := body["phone"]; ok {
		phone, _, err := optionalString(body, "phone", 30)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		input.Phone = phone
		input.PhoneSet = true
	}
	if _, ok := body["username"]; ok {
		username, _, err := optionalString(body, "username", 60)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		input.Username = username
		input.UsernameSet = true
	}
	if _, ok := body["role"]; ok {
		role, err := requiredString(body, "role", 40)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		input.Role = &role
	}
	if _, ok := body["status"]; ok {
		status, err := requiredString(body, "status", 40)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		input.Status = &status
	}
	if raw, ok := body["mustChangePassword"]; ok {
		value, err := decodeBool(raw)
		if err != nil {
			writeError(w, http.StatusBadRequest, "mustChangePassword must be true or false")
			return
		}
		input.MustChangePassword = &value
	}
	if _, ok := body["cpf"]; ok {
		cpf, _, err := optionalCPF(body)
		if err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		input.CPF = cpf
		input.CPFSet = true
	}

	user, err := h.repo.Update(r.Context(), id, input)
	if err != nil {
		writeRepoError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, user)
}

// Delete exclui um usuário.
//
// @Summary      Exclui um usuário
// @Description  Também remove os palpites ligados a esse usuário.
// @Tags         users
// @Param        id   path  string  true  "ID do usuário"
// @Success      204  "Usuário excluído"
// @Failure      400  {object}  model.ErrorResponse
// @Failure      404  {object}  model.ErrorResponse
// @Failure      500  {object}  model.ErrorResponse
// @Router       /users/{id} [delete]
func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, ok := userID(w, r)
	if !ok {
		return
	}

	if err := h.repo.Delete(r.Context(), id); err != nil {
		writeRepoError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func userID(w http.ResponseWriter, r *http.Request) (string, bool) {
	id := chi.URLParam(r, "id")
	if !idPattern.MatchString(id) {
		writeError(w, http.StatusBadRequest, "invalid user id")
		return "", false
	}
	return id, true
}

func decodeObject(r *http.Request) (map[string]json.RawMessage, error) {
	var body map[string]json.RawMessage
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&body); err != nil {
		return nil, errors.New("invalid json body")
	}
	return body, nil
}

func requiredString(body map[string]json.RawMessage, field string, max int) (string, error) {
	raw, ok := body[field]
	if !ok {
		return "", fmtField(field, "is required")
	}
	value, err := decodeString(raw)
	if err != nil || strings.TrimSpace(value) == "" {
		return "", fmtField(field, "is required")
	}
	value = strings.TrimSpace(value)
	if len(value) > max {
		return "", fmtField(field, "is too long")
	}
	return value, nil
}

func requiredEmail(body map[string]json.RawMessage) (string, error) {
	email, err := requiredString(body, "email", 180)
	if err != nil {
		return "", err
	}
	email = strings.ToLower(email)
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", errors.New("email is invalid")
	}
	return email, nil
}

func requiredPassword(body map[string]json.RawMessage) (string, error) {
	raw, ok := body["password"]
	if !ok {
		return "", errors.New("password is required")
	}
	value, err := decodeString(raw)
	if err != nil || strings.TrimSpace(value) == "" {
		return "", errors.New("password is required")
	}
	if len(value) < 6 {
		return "", errors.New("password must be at least 6 characters")
	}
	if len(value) > 72 {
		return "", errors.New("password must be at most 72 characters")
	}
	return value, nil
}

func optionalString(body map[string]json.RawMessage, field string, max int) (*string, bool, error) {
	raw, ok := body[field]
	if !ok || string(raw) == "null" {
		return nil, ok, nil
	}
	value, err := decodeString(raw)
	if err != nil {
		return nil, true, fmtField(field, "must be a string")
	}
	value = strings.TrimSpace(value)
	if value == "" {
		return nil, true, nil
	}
	if len(value) > max {
		return nil, true, fmtField(field, "is too long")
	}
	return &value, true, nil
}

func optionalCPF(body map[string]json.RawMessage) (*string, bool, error) {
	raw, ok := body["cpf"]
	if !ok || string(raw) == "null" {
		return nil, ok, nil
	}
	value, err := decodeString(raw)
	if err != nil {
		return nil, true, errors.New("cpf must be a string")
	}
	digits := strings.Map(func(r rune) rune {
		if unicode.IsDigit(r) {
			return r
		}
		return -1
	}, value)
	if digits == "" {
		return nil, true, nil
	}
	if len(digits) != 11 {
		return nil, true, errors.New("cpf must have 11 digits")
	}
	return &digits, true, nil
}

func decodeString(raw json.RawMessage) (string, error) {
	var value string
	if err := json.Unmarshal(raw, &value); err != nil {
		return "", err
	}
	return value, nil
}

func decodeBool(raw json.RawMessage) (bool, error) {
	var value bool
	if err := json.Unmarshal(raw, &value); err != nil {
		return false, err
	}
	return value, nil
}

func fmtField(field, message string) error {
	return errors.New(field + " " + message)
}

func writeRepoError(w http.ResponseWriter, err error) {
	var conflict *repository.ConflictError
	switch {
	case errors.Is(err, repository.ErrNotFound):
		writeError(w, http.StatusNotFound, "user not found")
	case errors.As(err, &conflict):
		writeError(w, http.StatusConflict, conflict.Field+" already registered")
	default:
		writeError(w, http.StatusInternalServerError, "unexpected error")
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
