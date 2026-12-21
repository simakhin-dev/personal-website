package handlers

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

func parseUUID(v string) (pgtype.UUID, error) {
	var id pgtype.UUID
	if err := id.Scan(v); err != nil {
		return pgtype.UUID{}, fmt.Errorf("invalid UUID")
	}
	return id, nil
}
