package tron

import (
	"context"
	"fmt"

	"github.com/fbsobreira/gotron-sdk/pkg/address"
	"github.com/fbsobreira/gotron-sdk/pkg/proto/api"
	"github.com/fbsobreira/gotron-sdk/pkg/proto/core"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/metadata"
)

type (
	tronClient struct {
		grpcClient   *grpc.ClientConn
		walletClient api.WalletClient
	}
)

var Client = &tronClient{}

func (t *tronClient) Init(grpcAddr, apiKey string) error {
	var err error
	t.grpcClient, t.walletClient, err = t.dialTronGrid(grpcAddr, apiKey)
	if err != nil {
		return err
	}
	return nil
}

func (t *tronClient) dialTronGrid(grpcAddr, apiKey string) (*grpc.ClientConn, api.WalletClient, error) {
	interceptor := grpc.WithUnaryInterceptor(makeAPIKeyInterceptor(apiKey))

	conn, _ := grpc.NewClient(
		grpcAddr,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
		interceptor,
	)

	return conn, api.NewWalletClient(conn), nil
}
func makeAPIKeyInterceptor(apiKey string) grpc.UnaryClientInterceptor {
	return func(
		ctx context.Context,
		method string,
		req, reply any,
		cc *grpc.ClientConn,
		invoker grpc.UnaryInvoker,
		opts ...grpc.CallOption,
	) error {
		if apiKey != "" {
			ctx = metadata.AppendToOutgoingContext(
				ctx,
				"TRON-PRO-API-KEY",
				apiKey,
			)
		}
		return invoker(ctx, method, req, reply, cc, opts...)
	}
}

func (t *tronClient) Close() {
	err := t.grpcClient.Close()
	if err != nil {
		return
	}
}

// GetAccountInfo 获取账户的信息
func (t *tronClient) GetAccountInfo(ctx context.Context, base58Addr string) (*core.Account, error) {
	if t.walletClient == nil {
		return nil, fmt.Errorf("walletClient not initialized")
	}

	addrBytes, err := address.Base58ToAddress(base58Addr)
	if err != nil {
		return nil, err
	}

	req := &core.Account{Address: addrBytes}
	return t.walletClient.GetAccount(ctx, req)
}

// GetAccountResource 获取账户的资源信息
func (t *tronClient) GetAccountResource(ctx context.Context, base58Addr string) (*api.AccountResourceMessage, error) {
	if t.walletClient == nil {
		return nil, fmt.Errorf("walletClient not initialized")
	}

	addrBytes, err := address.Base58ToAddress(base58Addr)
	if err != nil {
		return nil, err
	}

	req := &core.Account{Address: addrBytes}
	return t.walletClient.GetAccountResource(ctx, req)
}
