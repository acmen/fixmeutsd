package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

const appName = "fixmeusdt"
const dbFileName = "web3.db"

func DevDBPath() string {
	return filepath.Join("db", "data", dbFileName)
}

func UserDBPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	appDir := filepath.Join(dir, appName)
	if err := os.MkdirAll(appDir, 0755); err != nil {
		return "", err
	}
	return filepath.Join(appDir, dbFileName), nil
}

func fileExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	// 确保目标目录存在（如果你 UserDBPath 已经创建目录，这里可省略）
	_ = os.MkdirAll(filepath.Dir(dst), 0755)

	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer func() { _ = out.Close() }()

	if _, err := io.Copy(out, in); err != nil {
		return err
	}
	return out.Sync()
}

// OpenOrCopySeed ：只允许“用户库存在”或“从种子库复制”，否则报错
func OpenOrCopySeed(ctx context.Context) (*sql.DB, string, error) {
	userPath, err := UserDBPath()
	if err != nil {
		return nil, "", err
	}

	// 用户库不存在：必须从种子库复制
	if !fileExists(userPath) {
		devPath := DevDBPath()
		if !fileExists(devPath) {
			return nil, "", fmt.Errorf("seed db not found: %s", devPath)
		}
		if err := copyFile(devPath, userPath); err != nil {
			return nil, "", fmt.Errorf("copy seed db failed: %w", err)
		}
	}

	db, err := openSQLite(ctx, userPath)
	if err != nil {
		return nil, "", err
	}
	return db, userPath, nil
}

func openSQLite(ctx context.Context, path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", "file:"+path+"?_busy_timeout=5000&_foreign_keys=1")
	if err != nil {
		return nil, err
	}

	// 连接池参数（按需）
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	pragmas := []string{
		"PRAGMA journal_mode=WAL;",
		"PRAGMA synchronous=NORMAL;",
		"PRAGMA temp_store=MEMORY;",
	}
	for _, p := range pragmas {
		if _, err := db.ExecContext(ctx, p); err != nil {
			_ = db.Close()
			return nil, err
		}
	}

	// 提前验证（避免 sql.Open 延迟报错）
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}

	return db, nil
}
