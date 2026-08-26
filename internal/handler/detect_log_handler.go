package handler

import (
	"net/http"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/httpx"
)

func (s *Server) registerDetectLogRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/detect-logs", s.listDetectLogs)
	mux.HandleFunc("GET /api/detect-logs/{id}", s.getDetectLog)
	mux.HandleFunc("DELETE /api/detect-logs/{id}", s.deleteDetectLog)
}

func (s *Server) listDetectLogs(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.DetectLogFilter{
		Result:  r.URL.Query().Get("result"),
		Keyword: r.URL.Query().Get("keyword"),
	}
	items, total, err := s.svc.ListDetectLogs(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getDetectLog(w http.ResponseWriter, r *http.Request) {
	l, err := s.svc.GetDetectLog(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, l)
}

func (s *Server) deleteDetectLog(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteDetectLog(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
