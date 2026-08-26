package handler

import (
	"net/http"

	"sensitivefilter/internal/model"
	"sensitivefilter/pkg/httpx"
)

func (s *Server) registerWordRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /api/words", s.createWord)
	mux.HandleFunc("GET /api/words", s.listWords)
	mux.HandleFunc("GET /api/words/{id}", s.getWord)
	mux.HandleFunc("PUT /api/words/{id}", s.updateWord)
	mux.HandleFunc("DELETE /api/words/{id}", s.deleteWord)
}

type wordRequest struct {
	Term       string `json:"term"`
	CategoryID string `json:"category_id"`
	Level      string `json:"level"`
	Enabled    bool   `json:"enabled"`
}

func (s *Server) createWord(w http.ResponseWriter, r *http.Request) {
	var req wordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	word, err := s.svc.CreateWord(model.Word{
		Term: req.Term, CategoryID: req.CategoryID, Level: req.Level, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.Created(w, word)
}

func (s *Server) listWords(w http.ResponseWriter, r *http.Request) {
	pp := httpx.ParsePagination(r, 20, s.maxPageSize())
	filter := model.WordFilter{
		CategoryID: r.URL.Query().Get("category_id"),
		Level:      r.URL.Query().Get("level"),
		Keyword:    r.URL.Query().Get("keyword"),
	}
	if v := r.URL.Query().Get("enabled"); v != "" {
		b := v == "true" || v == "1"
		filter.Enabled = &b
	}
	items, total, err := s.svc.ListWords(filter, pp.Page, pp.Size)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, httpx.PageResult{
		Items:      items,
		Pagination: httpx.Pagination{Page: pp.Page, Size: pp.Size, Total: total},
	})
}

func (s *Server) getWord(w http.ResponseWriter, r *http.Request) {
	word, err := s.svc.GetWord(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, word)
}

func (s *Server) updateWord(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var req wordRequest
	if err := httpx.Decode(r, &req); err != nil {
		httpx.BadRequest(w, "请求体解析失败: "+err.Error())
		return
	}
	word, err := s.svc.UpdateWord(id, model.Word{
		Term: req.Term, CategoryID: req.CategoryID, Level: req.Level, Enabled: req.Enabled,
	})
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.OK(w, word)
}

func (s *Server) deleteWord(w http.ResponseWriter, r *http.Request) {
	if err := s.svc.DeleteWord(r.PathValue("id")); err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.NoContent(w)
}
