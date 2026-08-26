package handler

import (
	"net/http"

	"sensitivefilter/pkg/httpx"
)

func (s *Server) registerDetectRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/detect", s.detect)
}

type detectRequest struct {
	Content string `json:"content"`
}

func (s *Server) detect(w http.ResponseWriter, r *http.Request) {
	var req detectRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	res, err := s.svc.Detect(req.Content)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, res)
}
