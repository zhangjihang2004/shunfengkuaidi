package middleware

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type ctxKey string

const (
	CtxCourierId ctxKey = "courierId"
	CtxRole      ctxKey = "role"
	CtxOutletId  ctxKey = "outletId"
)

type CourierAuthMiddleware struct{}

func NewCourierAuthMiddleware() *CourierAuthMiddleware {
	return &CourierAuthMiddleware{}
}

// Handle 校验 JWT 中的 role 必须等于 1（快递员），并把 courierId/outletId 注入 ctx
func (m *CourierAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		role := getInt64FromCtx(ctx, "role")
		if role != 1 {
			httpx.Error(w, errForbidden("当前账号无快递员权限"))
			return
		}

		courierId := getInt64FromCtx(ctx, "courierId")
		if courierId <= 0 {
			httpx.Error(w, errUnauthorized("无效身份"))
			return
		}
		outletId := getInt64FromCtx(ctx, "outletId")

		ctx = context.WithValue(ctx, CtxCourierId, courierId)
		ctx = context.WithValue(ctx, CtxRole, role)
		ctx = context.WithValue(ctx, CtxOutletId, outletId)

		next(w, r.WithContext(ctx))
	}
}

func getInt64FromCtx(ctx context.Context, key string) int64 {
	v := ctx.Value(key)
	if v == nil {
		return 0
	}
	switch n := v.(type) {
	case float64:
		return int64(n)
	case int64:
		return n
	case json.Number:
		i, _ := n.Int64()
		return i
	}
	return 0
}

type bizError struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e *bizError) Error() string   { return e.Msg }
func (e *bizError) StatusCode() int { return e.Code }

func errForbidden(msg string) error    { return &bizError{Code: 403, Msg: msg} }
func errUnauthorized(msg string) error { return &bizError{Code: 401, Msg: msg} }

// GetCourierId 从 context 安全获取 courierId
func GetCourierId(ctx context.Context) (int64, bool) {
	v, ok := ctx.Value(CtxCourierId).(int64)
	return v, ok && v > 0
}
