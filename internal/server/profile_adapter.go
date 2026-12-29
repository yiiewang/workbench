package server

import (
	"github.com/yiiewang/workbench/internal/profile"
)

func newProfileService(s *Server) *profile.Service {
	if s == nil || s.db == nil {
		return nil
	}
	return profile.NewService(s.db, true)
}
