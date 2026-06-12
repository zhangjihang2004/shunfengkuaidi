package delivery

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"sfexpress/courier/api/internal/logic/delivery"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
)

func DeliveryScanHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.DeliveryScanReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := delivery.NewDeliveryScanLogic(r.Context(), svcCtx)
		resp, err := l.DeliveryScan(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
