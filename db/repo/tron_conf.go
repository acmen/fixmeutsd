package repo

import (
	"context"
	"database/sql"
	"errors"
)

type (
	tronConf struct {
		db *sql.DB
	}

	TronConfEntity struct {
		Id       int64  `db:"id"`
		Title    string `db:"title"`
		GrpcAddr string `db:"grpc_addr"`
		Token    string `db:"token"`
		Status   bool   `db:"status"`
		Deleted  bool   `db:"deleted"`
	}
)

var TronConfRepo = &tronConf{}

func (a *tronConf) Init(db *sql.DB) {
	TronConfRepo.db = db
}

// GetConf 获取配置的信息
func (a *tronConf) GetConf(ctx context.Context) (*TronConfEntity, error) {
	row := a.db.QueryRowContext(ctx, `
SELECT
  id, title, grpc_addr, token, status, deleted
FROM tron_conf
LIMIT 1
`)

	var c TronConfEntity
	err := row.Scan(
		&c.Id,
		&c.Title,
		&c.GrpcAddr,
		&c.Token,
		&c.Status,
		&c.Deleted,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (a *tronConf) SaveConf(ctx context.Context, c *TronConfEntity) error {
	sqlStr := `
UPDATE tron_conf
SET title = ?, grpc_addr = ?, token = ?, status = ?
WHERE id = ?
`

	_, err := a.db.ExecContext(
		ctx,
		sqlStr,
		c.Title,
		c.GrpcAddr,
		c.Token,
		c.Status,
		c.Id,
	)
	return err
}
