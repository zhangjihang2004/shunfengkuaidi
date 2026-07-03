package handler

import (
	"net/http"
	"strconv"

	"demo/cabinet-api/internal/logic"
	"demo/cabinet-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func AdminCabinetStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, err)
			return
		}

		l := logic.NewAdminCabinetStatusLogic(r.Context(), svcCtx)
		resp, err := l.AdminCabinetStatus(id)
		if err != nil {
			httpx.Error(w, err)
		} else {
			httpx.OkJson(w, resp)
		}
	}
}
