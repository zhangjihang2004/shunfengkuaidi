package health

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func HealthHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		httpx.OkJson(w, map[string]string{"status": "ok"})
	}
}
