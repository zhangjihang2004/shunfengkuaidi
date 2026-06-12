// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.1

package pickup

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"sfexpress/courier/api/internal/logic/pickup"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
)

func PickupSmsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.PickupSmsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := pickup.NewPickupSmsLogic(r.Context(), svcCtx)
		resp, err := l.PickupSms(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
