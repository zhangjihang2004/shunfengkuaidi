package handler

import (
	"net/http"
	"strconv"

	"demo/cabinet-api/internal/logic"
	"demo/cabinet-api/internal/svc"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func CourierBoxesHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		idStr := r.PathValue("id")
		id, err := strconv.ParseInt(idStr, 10, 64)
		if err != nil {
			httpx.Error(w, err)
			return
		}

		l := logic.NewCourierBoxesLogic(r.Context(), svcCtx)
		resp, err := l.CourierBoxes(id)
		if err != nil {
			httpx.Error(w, err)
		} else {
			httpx.OkJson(w, resp)
		}
	}
}
