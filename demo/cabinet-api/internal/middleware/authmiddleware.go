package middleware

import (
	"context"
	"demo/common/errorx"
	"demo/common/jwt"
	"net/http"
	"strings"

	"github.com/zeromicro/go-zero/core/logx"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type AuthMiddleware struct {
}

func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

func (m *AuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		auth := r.Header.Get("Authorization")
		if auth == "" {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{
				"code": errorx.CodeTokenInvalid,
				"msg":  "missing token",
			})
			return
		}

		token := strings.TrimPrefix(auth, "Bearer ")
		claims, err := jwt.ParseToken(token)
		if err != nil {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]interface{}{
				"code": errorx.CodeTokenInvalid,
				"msg":  err.Error(),
			})
			return
		}

		r = r.WithContext(context.WithValue(r.Context(), "userId", claims.UserId))
		r = r.WithContext(context.WithValue(r.Context(), "phone", claims.Phone))
		r = r.WithContext(context.WithValue(r.Context(), "role", claims.Role))

		next(w, r)
	}
}
