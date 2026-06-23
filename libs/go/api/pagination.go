package api

import (
	shared "github.com/vtuanjsorg/monorepo/libs/gobuf/shared/v1"
)

// PaginateRequest extracts skip, limit, and cursor from a PaginationRequest.
// Skip can be set directly or derived from page number.
// Limit defaults to 50 when not set or ≤ 0.
func PaginateRequest(p *shared.PaginationRequest) (offset, limit int, cursor string) {
	if p != nil {
		limit = int(p.Limit)
		cursor = p.Cursor
		if p.Skip > 0 {
			offset = int(p.Skip)
		} else if p.Page > 1 {
			offset = int(p.Page-1) * limit
		}
	}
	if limit <= 0 {
		limit = 50
	}
	return
}

// PaginationResponse builds a PaginationResponse proto message.
func PaginationResponse(total, skip, limit int, cursor string) *shared.PaginationResponse {
	return &shared.PaginationResponse{
		Total:  int32(total),
		Skip:   int32(skip),
		Limit:  int32(limit),
		Cursor: cursor,
	}
}
