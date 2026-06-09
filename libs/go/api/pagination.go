package api

import (
	commonv1 "github.com/vtuanjsorg/monorepo/libs/go/buf/common/v1"
)

// PaginateRequest extracts skip, limit, and offset from a PaginationRequest.
// Skip can be set directly or derived from page number.
// Limit defaults to 50 when not set or ≤ 0.
func PaginateRequest(p *commonv1.PaginationRequest) (skip, limit int, offset string) {
	if p != nil {
		limit = int(p.Limit)
		offset = p.Offset
		if p.Skip > 0 {
			skip = int(p.Skip)
		} else if p.Page > 1 {
			skip = int(p.Page-1) * limit
		}
	}
	if limit <= 0 {
		limit = 50
	}
	return
}

// PaginationResponse builds a PaginationResponse proto message.
func PaginationResponse(total, skip, limit int, offset string) *commonv1.PaginationResponse {
	return &commonv1.PaginationResponse{
		Total:  int32(total),
		Skip:   int32(skip),
		Limit:  int32(limit),
		Offset: offset,
	}
}
