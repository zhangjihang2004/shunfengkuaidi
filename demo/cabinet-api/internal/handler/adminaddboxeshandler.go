package handler

import (
	"net/http"
	"strconv"

	"demo/cabinet-api/internal/logic"
	"demo/cabinet-api/internal/svc"
	"demo/cabinet-api/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func AdminAddBoxesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, err)
			return
		}

		var req types.AddBoxesReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.Error(w, err)
			return
		}

		l := logic.NewAdminAddBoxesLogic(r.Context(), svcCtx)
		resp, err := l.AdminAddBoxes(id, &req)
		if err != nil {
			httpx.Error(w, err)
		} else {
			httpx.OkJson(w, resp)
		}
	}
}
