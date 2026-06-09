package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/PATRICKKK15/auth-service/auth"
	"github.com/PATRICKKK15/auth-service/store"
)

type registerRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func Register(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req registerRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		if req.Email == "" || req.Password == "" {
			writeError(w, http.StatusBadRequest, "email and password are required")
			return
		}

		hash, err := auth.HashPassword(req.Password)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to process password")
			return
		}

		err = s.Save(store.User{
			Email:        req.Email,
			PasswordHash: hash,
		})
		if err == store.ErrUserExists {
			writeError(w, http.StatusConflict, "user already exists")
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, "failed to save user")
			return
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"message": "user registered"})
	}
}
