package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	jwtlib "github.com/golang-jwt/jwt/v5"
)

type authClaims struct {
	Hash string `json:"hash"`
	jwtlib.RegisteredClaims
}

func passwordHash(pass string) string {
	sum := sha256.Sum256([]byte(pass))
	return hex.EncodeToString(sum[:])
}

func createToken(pass string) (string, error) {
	claims := authClaims{
		Hash: passwordHash(pass),
		RegisteredClaims: jwtlib.RegisteredClaims{
			ExpiresAt: jwtlib.NewNumericDate(time.Now().Add(8 * time.Hour)),
		},
	}
	token := jwtlib.NewWithClaims(jwtlib.SigningMethodHS256, claims)
	return token.SignedString([]byte(pass))
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Password string `json:"password"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, map[string]string{"error": "Неверный пароль"}, http.StatusBadRequest)
		return
	}

	pass := os.Getenv("TODO_PASSWORD")
	if req.Password != pass {
		writeJSON(w, map[string]string{"error": "Неверный пароль"}, http.StatusBadRequest)
		return
	}

	token, err := createToken(pass)
	if err != nil {
		writeJSON(w, map[string]string{"error": "Неверный пароль"}, http.StatusBadRequest)
		return
	}

	writeJSON(w, map[string]string{"token": token}, http.StatusOK)
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// смотрим наличие пароля
		pass := os.Getenv("TODO_PASSWORD")
		if len(pass) == 0 {
			next(w, r)
			return
		}

		var jwt string // JWT-токен из куки
		// получаем куку
		cookie, err := r.Cookie("token")
		if err == nil {
			jwt = cookie.Value
		}
		var valid bool
		// здесь код для валидации и проверки JWT-токена
		claims := &authClaims{}
		token, err := jwtlib.ParseWithClaims(jwt, claims, func(t *jwtlib.Token) (any, error) {
			return []byte(pass), nil
		})
		if err == nil && token.Valid && claims.Hash == passwordHash(pass) {
			valid = true
		}

		if !valid {
			// возвращаем ошибку авторизации 401
			http.Error(w, "Authentification required", http.StatusUnauthorized)
			return
		}

		next(w, r)
	})
}
