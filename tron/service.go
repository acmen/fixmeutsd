package tron

import (
	"context"
	"errors"
	"fixmeusdt/db/repo"
	"fmt"
	"time"

	"github.com/fbsobreira/gotron-sdk/pkg/address"
)

type (
	tronService struct {
	}
)

var Service = &tronService{}

func (s *tronService) AddressInfo(addr string) (string, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	acc, err := Client.GetAccountInfo(ctx, addr)

	if err != nil {
		fmt.Printf("GetAccountInfo error: %v\n", err)
		return "", err
	}

	fmt.Printf("GetAccountInfo: %v\n", acc)
	fmt.Printf("GetAccountBalance: %s\n", address.Address(acc.Address).String())

	return address.Address(acc.Address).String(), nil

}

func (s *tronService) ConfigInfo() (*repo.TronConfEntity, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	data, err := repo.TronConfRepo.GetConf(ctx)
	if err != nil {
		fmt.Printf("GetConf error: %v\n", err)
		return nil, err
	}

	return data, nil

}

func (s *tronService) SaveConf(conf *repo.TronConfEntity) error {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	fmt.Printf("SaveConf: %v\n", conf)

	return repo.TronConfRepo.SaveConf(ctx, conf)
}

// FlashWalletInfo 刷新钱包的信息
func (s *tronService) FlashWalletInfo(id int) error {

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Second)
	defer cancel()

	tronWalletInfo, err := repo.TronWalletInfoRepo.InfoById(ctx, id)
	if err != nil {
		return err
	}

	if tronWalletInfo == nil {
		return errors.New("walletInfo is nil")
	}

	account, err := Client.GetAccountInfo(ctx, tronWalletInfo.Address)
	if err != nil {
		return err
	}

	accountResource, err := Client.GetAccountResource(ctx, tronWalletInfo.Address)
	if err != nil {
		return err
	}

	tronWalletInfo.WalletType = int32(account.Type)
	tronWalletInfo.Balance = account.Balance
	tronWalletInfo.EnergyLimit = accountResource.EnergyLimit
	tronWalletInfo.EnergyUsed = accountResource.EnergyUsed
	tronWalletInfo.NetUsed = accountResource.NetUsed
	tronWalletInfo.NetLimit = accountResource.NetLimit
	tronWalletInfo.FreeNetUsed = accountResource.FreeNetUsed
	tronWalletInfo.FreeNetLimit = accountResource.FreeNetLimit

	err = repo.TronWalletInfoRepo.SaveWalletInfo(ctx, tronWalletInfo)

	return err
}

// ListAllWalletInfo 列出所有的钱包的数据信息
func (s *tronService) ListAllWalletInfo() ([]repo.TronWalletInfoEntity, error) {

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	data, err := repo.TronWalletInfoRepo.AllWalletInfo(ctx)
	if err != nil {
		return nil, err
	}

	return data, nil
}
