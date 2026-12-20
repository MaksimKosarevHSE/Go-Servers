package user

import (
	"encoding/json"
	"io"
	"net/http"

	domainuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/domain/user"
	httpapi "github.com/MaksimKosarevHSE/go-simple-servers/internal/http"
	"github.com/MaksimKosarevHSE/go-simple-servers/internal/http/domainerror"
	serviceuser "github.com/MaksimKosarevHSE/go-simple-servers/internal/service/user"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

type Handler struct {
	userService UserService
}

func NewHandler(
	userService UserService,
) *Handler {
	return &Handler{
		userService: userService,
	}
}

func (h *Handler) GetUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		domainerror.WriteInvalidRequest(w, "user id must be a valid UUID")
		return
	}

	usr, err := h.userService.GetUser(id)
	if err != nil {
		domainerror.WriteError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, toDto(usr))
}

func (h *Handler) ListUsers(w http.ResponseWriter, _ *http.Request) {
	users, err := h.userService.ListUsers()
	if err != nil {
		domainerror.WriteError(w, err)
		return
	}

	response := make([]userResponse, 0, len(users))
	for _, user := range users {
		response = append(response, toDto(user))
	}
	httpapi.WriteJSON(w, http.StatusOK, response)
}

func (h *Handler) CreateUser(w http.ResponseWriter, r *http.Request) {
	name, ok := readUserName(w, r)
	if !ok {
		return
	}

	usr, err := h.userService.CreateUser(name)
	if err != nil {
		domainerror.WriteError(w, err)
		return
	}

	response := toDto(usr)
	w.Header().Set("Location", r.URL.Path+"/"+response.ID)
	httpapi.WriteJSON(w, http.StatusCreated, response)
}

func (h *Handler) UpdateUser(w http.ResponseWriter, r *http.Request) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		domainerror.WriteInvalidRequest(w, "user id must be a valid UUID")
		return
	}

	name, ok := readUserName(w, r)
	if !ok {
		return
	}

	usr, err := h.userService.UpdateUser(serviceuser.UpdateInput{
		ID:   id,
		Name: name,
	})
	if err != nil {
		domainerror.WriteError(w, err)
		return
	}

	httpapi.WriteJSON(w, http.StatusOK, toDto(usr))
}

func readUserName(w http.ResponseWriter, r *http.Request) (string, bool) {
	decoder := json.NewDecoder(r.Body)
	var request *userNameRequest
	if err := decoder.Decode(&request); err != nil || request == nil {
		domainerror.WriteInvalidRequest(w, "request body must be a JSON object")
		return "", false
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); err != io.EOF {
		domainerror.WriteInvalidRequest(w, "request body must contain a single JSON object")
		return "", false
	}
	return request.Name, true
}

func toDto(domainUser domainuser.User) userResponse {
	return userResponse{
		ID:             domainUser.ID.String(),
		Name:           domainUser.Name,
		ProfileVersion: domainUser.ProfileVersion,
	}
}
