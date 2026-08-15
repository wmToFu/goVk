package postgres

import (
	"errors"
	"github.com/jackc/pgx/v5"
)

func isNoRows(err error) bool {
	return err != nil && errors.Is(err, pgx.ErrNoRows)
}
