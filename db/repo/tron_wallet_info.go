package repo

import (
	"context"
	"database/sql"
	"errors"
)

type (
	tronWalletInfo struct {
		db *sql.DB
	}

	TronWalletInfoEntity struct {
		Id           int    `db:"id"`
		Title        string `db:"title"`
		Address      string `db:"address"`
		WalletType   int32  `db:"wallet_type" description:"1 监控钱包 2 控制钱包"`
		Type         int    `db:"type"`
		Balance      int64  `db:"balance"`
		EnergyLimit  int64  `db:"energy_limit"`
		EnergyUsed   int64  `db:"energy_used"`
		NetUsed      int64  `db:"net_used"`
		NetLimit     int64  `db:"net_limit"`
		FreeNetUsed  int64  `db:"free_net_used"`
		FreeNetLimit int64  `db:"free_net_limit"`
		CreateTime   int64  `db:"create_time"`
		Status       int    `db:"status" description:"1 启用 0 不启用"`
	}
)

var TronWalletInfoRepo = &tronWalletInfo{}

// Init 初始化
func (receiver *tronWalletInfo) Init(db *sql.DB) {
	receiver.db = db
}

// AllWalletInfo 所有钱包的数据信息
func (receiver *tronWalletInfo) AllWalletInfo(ctx context.Context) ([]TronWalletInfoEntity, error) {
	rows, err := receiver.db.QueryContext(ctx, `
	SELECT
	  id, title, address, wallet_type, type, balance, energy_limit, energy_used, net_used, net_limit, free_net_used, free_net_limit, create_time, status
	FROM tron_wallet_info
	WHERE status = 1 ORDER BY create_time 
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var list []TronWalletInfoEntity
	for rows.Next() {
		var c TronWalletInfoEntity
		if err := rows.Scan(
			&c.Id,
			&c.Title,
			&c.Address,
			&c.Type,
			&c.Balance,
			&c.EnergyLimit,
			&c.EnergyUsed,
			&c.NetUsed,
			&c.NetLimit,
			&c.FreeNetUsed,
			&c.FreeNetLimit,
			&c.CreateTime,
			&c.Status,
		); err != nil {
			return nil, err
		}
		list = append(list, c)
	}

	// 必须检查 rows.Err()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return list, nil
}

// InfoById 根据id 获取信息
func (receiver *tronWalletInfo) InfoById(ctx context.Context, id int) (*TronWalletInfoEntity, error) {
	row := receiver.db.QueryRowContext(ctx, `
	SELECT
	  id, title, address, wallet_type, type, balance, energy_limit, energy_used, net_used, net_limit, free_net_used, free_net_limit, create_time, status
	FROM tron_wallet_info
	WHERE id = ?
`, id)

	var c = TronWalletInfoEntity{}
	err := row.Scan(
		&c.Id,
		&c.Title,
		&c.Address,
		&c.Type,
		&c.Balance,
		&c.EnergyLimit,
		&c.EnergyUsed,
		&c.NetUsed,
		&c.NetLimit,
		&c.FreeNetUsed,
		&c.FreeNetLimit,
		&c.CreateTime,
		&c.Status,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &c, nil
}

func (receiver *tronWalletInfo) SaveWalletInfo(ctx context.Context, c *TronWalletInfoEntity) error {
	sqlStr := `
UPDATE tron_wallet_info
SET title = ?, type = ?, balance = ?, energy_limit = ?, energy_used = ?, net_used = ?, net_limit = ?, free_net_used = ?, free_net_limit = ?
WHERE id = ?
`

	_, err := receiver.db.ExecContext(
		ctx,
		sqlStr,
		c.Title,
		c.Type,
		c.Balance,
		c.EnergyLimit,
		c.EnergyUsed,
		c.NetUsed,
		c.NetLimit,
		c.FreeNetUsed,
		c.FreeNetLimit,
		c.Id,
	)
	return err
}
