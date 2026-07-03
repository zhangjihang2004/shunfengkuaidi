package handler

import (
	"net/http"

	"demo/cabinet-api/internal/logic"
	"demo/cabinet-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func AdminListCabinetsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := logic.NewAdminListCabinetsLogic(r.Context(), svcCtx)
		resp, err := l.AdminListCabinets()
		if err != nil {
			httpx.Error(w, err)
		} else {
			httpx.OkJson(w, resp)
		}
	}
}
