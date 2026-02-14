package user

import (
	"encoding/json"
	"jgcxtech.com/go-web-dev/internal/auth"
	"jgcxtech.com/go-web-dev/internal/middleware"
	"jgcxtech.com/go-web-dev/pkg/response"
	"net/http"
	"strconv"
)

type Handler struct {
	s *Service
}

func NewHandler(s *Service) *Handler {
	return &Handler{s}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	err := h.s.CreateUser("liweidong", "Harbork4275", "male")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Write([]byte("Hello,World!"))
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	token, err := auth.GenerateToken(101)
	if err != nil {
		http.Error(w, "Token generate fail", http.StatusInternalServerError)
		return
	}
	response.JSON(w, http.StatusOK, map[string]string{"token": token}, "Login successfully")
}

func (h *Handler) Test(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hello"))
}

func (h *Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	userID, ok := r.Context().Value(middleware.UserIDKey).(int)
	if !ok {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
	response.JSON(w, http.StatusOK, userID, "Get profile successfully")
	return
	id, _ := strconv.Atoi(r.PathValue("id"))
	u, err := h.s.GetUser(id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(&u)
}
