package message

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"sfexpress/courier/api/internal/logic/message"
	"sfexpress/courier/api/internal/svc"
	"sfexpress/courier/api/internal/types"
)

func MessageReadHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MessageReadReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := message.NewMessageReadLogic(r.Context(), svcCtx)
		resp, err := l.MessageRead(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
