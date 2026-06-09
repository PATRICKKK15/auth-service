package auth

import (
	"github.com/pquerna/otp/totp"
)

type TOTPKey struct {
	Secret string
	QRURL  string
}

func GenerateTOTP(email string) (TOTPKey, error) {
	key, err := totp.Generate(totp.GenerateOpts{
		Issuer:      "AuthService",
		AccountName: email,
	})
	if err != nil {
		return TOTPKey{}, err
	}

	return TOTPKey{
		Secret: key.Secret(),
		QRURL:  key.URL(),
	}, nil
}

func ValidateTOTP(secret, code string) bool {
	return totp.Validate(code, secret)
}
