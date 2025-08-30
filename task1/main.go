package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	fmt.Println("=== Task 1 ===")

	// 连接到以太坊测试网络
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/a9e922566d1746b3bfc0e8a7db71a874")
	if err != nil {
		log.Fatal("Failed to connect to Ethereum client:", err)
	}
	defer client.Close()

	fmt.Println("Successfully connected to Ethereum Sepolia testnet")

	err = runTask1(client)
	if err != nil {
		log.Fatal("Task 1 failed:", err)
	}

	fmt.Println("Task 1 completed successfully!")
}

// runTask1
func runTask1(client *ethclient.Client) error {
	// * 查询区块
	blockNumber := big.NewInt(5671744)
	block, err := client.BlockByNumber(context.Background(), blockNumber)
	if err != nil {
		return err
	}
	fmt.Println(block.Number().Uint64())
	fmt.Println(block.Time())
	fmt.Println(block.Difficulty().Uint64())
	fmt.Println(block.Hash().Hex())
	fmt.Println(len(block.Transactions()))
	count, err := client.TransactionCount(context.Background(), block.Hash())

	fmt.Println(count)

	// * 发送交易
	// * 填入私钥
	privKey, err := crypto.HexToECDSA("xxxxxxxxxxxxxxxxxxx")
	if err != nil {
		return err
	}

	pubKey, ok := privKey.Public().(*ecdsa.PublicKey)
	if !ok {
		return fmt.Errorf("cannot assert type: publicKey is not of type *ecdsa.PublicKey")
	}

	// 获取地址
	fromAddress := crypto.PubkeyToAddress(*pubKey)

	// 获取nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		return err
	}

	value := big.NewInt(1700000000000000) // 0.0017 ETH in Wei
	gasLimit := uint64(21000)
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		return err
	}

	toAddress := common.HexToAddress("0x705aD24BdD47e3ebB7D131fb7a08C92E87BADfF2")
	tx := types.NewTransaction(nonce, toAddress, value, gasLimit, gasPrice, nil)

	// 签名
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		return err
	}

	signedTx, err := types.SignTx(tx, types.NewEIP155Signer(chainID), privKey)
	if err != nil {
		return err
	}

	err = client.SendTransaction(context.Background(), signedTx)
	if err != nil {
		return err
	}

	fmt.Printf("Transaction sent: %s\n", signedTx.Hash().Hex())

	return nil
}
