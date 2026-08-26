package handler

import (
	"net/http"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/httpx"
)

func (s *Server) registerHitRecordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/hit-records", s.createHitRecord)
	mux.HandleFunc("GET /api/hit-records", s.listHitRecords)
	mux.HandleFunc("GET /api/hit-records/{id}", s.getHitRecord)
	mux.HandleFunc("DELETE /api/hit-records/{id}", s.deleteHitRecord)
}

type hitRecordRequest struct {
	WordID      string `json:"word_id"`
	Term        string `json:"term"`
	ContentHash string `json:"content_hash"`
	Position    int    `json:"position"`
	Mode        string `json:"mode"`
}

func (s *Server) createHitRecord(w http.ResponseWriter, r *http.Request) {
	var req hitRecordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	h, err := s.svc.CreateHitRecord(model.HitRecord{
		WordID: req.WordID, Term: req.Term, ContentHash: req.ContentHash, Position: req.Position, Mode: req.Mode,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, h)
}

func (s *Server) listHitRecords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.HitRecordFilter{
		WordID:      r.URL.Query().Get("word_id"),
		ContentHash: r.URL.Query().Get("content_hash"),
	}
	items, total, err := s.svc.ListHitRecords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getHitRecord(w http.ResponseWriter, r *http.Request) {
	h, err := s.svc.GetHitRecord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, h)
}

func (s *Server) deleteHitRecord(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteHitRecord(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
