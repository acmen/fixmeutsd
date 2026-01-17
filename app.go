package main

import (
	"context"
	"fixmeusdt/db/repo"
	"fixmeusdt/db/sqlite"
	"fixmeusdt/tron"
	"fmt"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called at application startup
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx

	//grpcAddr := "grpc.nile.trongrid.io:50051"
	//err := tron.Client.Init(grpcAddr, "c9c0b857-a145-4dcd-a7ca-0de5563c7814")
	//if err != nil {
	//	panic(err)
	//}

	db, dbpath, err := sqlite.OpenOrCopySeed(ctx)
	if err != nil {
		panic(err)
	}

	fmt.Printf("OpenOrCopySeed: %v\n", dbpath)

	// 初始化db repo 信息
	repo.TronConfRepo.Init(db)
	repo.TronWalletInfoRepo.Init(db)

}

// is called after front-end resources have been loaded
func (a App) domReady(ctx context.Context) {
	// Add your action here
}

// beforeClose is called when the application is about to quit,
// either by clicking the window close button or calling runtime.Quit.
// Returning true will cause the application to continue, false will continue shutdown as normal.
func (a *App) beforeClose(ctx context.Context) (prevent bool) {
	return false
}

// shutdown is called at application termination
func (a *App) shutdown(ctx context.Context) {

	// 关闭一下 tron 的客户端
	defer tron.Client.Close()
}
