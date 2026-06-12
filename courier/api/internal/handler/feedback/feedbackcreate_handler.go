package feedback

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	"sfexpress/courier/api/internal/logic/feedback"
	"sfexpress/courier/api/internal/svc"
)

func FeedbackCreateHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := feedback.NewFeedbackCreateLogic(r.Context(), svcCtx)
		resp, err := l.FeedbackCreate(r)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
