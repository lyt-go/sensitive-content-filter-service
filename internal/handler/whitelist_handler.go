package handler

import (
	"net/http"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/httpx"
)

func (s *Server) registerWhitelistRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/whitelist", s.createWhitelist)
	mux.HandleFunc("GET /api/whitelist", s.listWhitelist)
	mux.HandleFunc("GET /api/whitelist/{id}", s.getWhitelist)
	mux.HandleFunc("PUT /api/whitelist/{id}", s.updateWhitelist)
	mux.HandleFunc("DELETE /api/whitelist/{id}", s.deleteWhitelist)
}

type whitelistRequest struct {
	Term   string `json:"term"`
	Reason string `json:"reason"`
}

func (s *Server) createWhitelist(w http.ResponseWriter, r *http.Request) {
	var req whitelistRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	wl, err := s.svc.CreateWhitelist(model.Whitelist{Term: req.Term, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, wl)
}

func (s *Server) listWhitelist(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 50, s.maxPageSize())
	filter := model.WhitelistFilter{Keyword: r.URL.Query().Get("keyword")}
	items, total, err := s.svc.ListWhitelist(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getWhitelist(w http.ResponseWriter, r *http.Request) {
	wl, err := s.svc.GetWhitelist(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wl)
}

func (s *Server) updateWhitelist(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req whitelistRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	wl, err := s.svc.UpdateWhitelist(id, model.Whitelist{Term: req.Term, Reason: req.Reason})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, wl)
}

func (s *Server) deleteWhitelist(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteWhitelist(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
