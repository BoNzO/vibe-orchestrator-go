package web

import (
	"github.com/BoNzO/vibe-boilerplate-go/internal/contracts"
	"github.com/BoNzO/vibe-boilerplate-go/internal/logging"
	"github.com/BoNzO/vibe-boilerplate-go/internal/storage"
)

// NewServerLegacyForTest keeps legacy route tests available in go test only.
func NewServerLegacyForTest(db *storage.DB, cfg contracts.Config, workspace, token string, log *logging.Logger) (*Server, error) {
	s, err := NewServer(db, cfg, workspace, token, log)
	if err != nil {
		return nil, err
	}
	s.legacyTest = true
	return s, nil
}
