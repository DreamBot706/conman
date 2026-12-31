package daemon

import (
	"context"

	"github.com/DreamBot706/conman/internal/api"
)

func (s *Server) Version(ctx context.Context, req *api.VersionRequest) (*api.VersionResponse, error) {
	info := s.versionInfo
	return &api.VersionResponse{
		DaemonVersion: info.Version,
		RuntimeName: info.RunTime,
		RuntimeVersion: info.RunTimeVersion,
	}, nil
}