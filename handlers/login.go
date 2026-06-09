package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/PATRICKKK15/auth-service/auth"
	"github.com/PATRICKKK15/auth-service/store"
)

type loginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

type loginResponse struct {
	TOTPSecret string `json:"totp_secret"`
	QRURL      string `json:"qr_url"`
}

func Login(s *store.Store) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req loginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			writeError(w, http.StatusBadRequest, "invalid request body")
			return
		}

		user, err := s.Find(req.Email)
		if err == store.ErrUserNotFound {
			writeError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}

		if !auth.CheckPassword(req.Password, user.PasswordHash) {
			writeError(w, http.StatusUnauthorized, "invalid credentials")
			return
		}

		if user.TOTPSecret == "" {
			key, err := auth.GenerateTOTP(req.Email)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "failed to generate TOTP")
				return
			}

			user.TOTPSecret = key.Secret
			s.Update(user)

			json.NewEncoder(w).Encode(loginResponse{
				TOTPSecret: key.Secret,
				QRURL:      key.QRURL,
			})
			return
		}

		json.NewEncoder(w).Encode(loginResponse{
			TOTPSecret: user.TOTPSecret,
		})
	}
}
