package handler

import (
	"net/http"

	"demo/cabinet-api/internal/logic"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func AdminCreateCabinetHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.CreateCabinetReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := logic.NewAdminCreateCabinetLogic(r.Context(), svcCtx)
		resp, err := l.AdminCreateCabinet(&req)
		if err != nil {
			httpx.Error(w, err)
		} else {
			httpx.OkJson(w, resp)
		}
	}
}
