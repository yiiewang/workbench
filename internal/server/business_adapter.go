package server

import (
	"github.com/yiiewang/workbench/internal/business"
	"github.com/yiiewang/workbench/internal/db"
)

func newBusinessService(s *Server) *business.Service {
	if s == nil || s.db == nil {
		return nil
	}
	return business.NewService(db.NewBusinessStore(s.db), true)
}
