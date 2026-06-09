package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/PATRICKKK15/auth-service/auth"
	"github.com/PATRICKKK15/auth-service/store"
)

type verifyRequest struct {
	Email string `json:"email"`
	Code  string `json:"code"`
}

func Verify(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req verifyRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		user, err := s.Find(req.Email)
		if err == store.ErrUserNotFound {
			writeError(w, http.StatusUnauthorized, "user not found")
			return
		}

		if user.TOTPSecret == "" {
			writeError(w, http.StatusBadRequest, "TOTP not set up for this user")
			return
		}

		ok := auth.ValidateTOTP(user.TOTPSecret, req.Code)
		json.NewEncoder(w).Encode(map[string]bool{"authenticated": ok})
	}
}
