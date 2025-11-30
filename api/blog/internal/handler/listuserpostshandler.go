// Code scaffolded by goctl. Safe to edit.
// goctl 1.9.2

package handler

import (
	"net/http"

	"blog.io/api/blog/internal/logic"
	"blog.io/api/blog/internal/svc"
	"blog.io/api/blog/internal/types"
	"github.com/zeromicro/go-zero/rest/httpx"
)

func ListUserPostsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.ListUserPostsRequest
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}

		l := logic.NewListUserPostsLogic(r.Context(), svcCtx)
		resp, err := l.ListUserPosts(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
