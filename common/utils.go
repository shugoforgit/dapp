package common

import (
	"context"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
)

// ConnectToEthereum 连接到以太坊网络
func ConnectToEthereum(url string) (*ethclient.Client, error) {
	client, err := ethclient.Dial(url)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to Ethereum: %v", err)
	}
	return client, nil
}

// GetLatestBlockNumber 获取最新区块号
func GetLatestBlockNumber(client *ethclient.Client) (*big.Int, error) {
	blockNumber, err := client.BlockNumber(context.Background())
	if err != nil {
		return nil, fmt.Errorf("failed to get block number: %v", err)
	}
	return big.NewInt(int64(blockNumber)), nil
}

// GetBalance 获取地址余额
func GetBalance(client *ethclient.Client, address string) (*big.Int, error) {
	account := common.HexToAddress(address)
	balance, err := client.BalanceAt(context.Background(), account, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to get balance: %v", err)
	}
	return balance, nil
}

// WeiToEther 将Wei转换为Ether
func WeiToEther(wei *big.Int) *big.Float {
	ether := new(big.Float)
	ether.SetString(wei.String())
	return ether.Quo(ether, big.NewFloat(1e18))
}

// EtherToWei 将Ether转换为Wei
func EtherToWei(ether *big.Float) *big.Int {
	wei := new(big.Float)
	wei.Mul(ether, big.NewFloat(1e18))
	result := new(big.Int)
	wei.Int(result)
	return result
}
