package stat

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"sfexpress/courier/api/internal/logic/stat"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
)

func StatTodayHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.StatTodayReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := stat.NewStatTodayLogic(r.Context(), svcCtx)
		resp, err := l.StatToday(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
