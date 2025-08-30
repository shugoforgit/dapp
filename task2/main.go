package main

import (
	"context"
	"crypto/ecdsa"
	"fmt"
	"log"
	"math/big"

	"dapp/task2/contracts"

	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/ethclient"
)

// * 设置为 true 部署新合约，false 连接已存在合约
// * 需要自己部署测试的话， 修改下面连接网络和私钥
// * 已经部署好的合约地址 0x3cE0b6B9CB238B9382856ad1B8588F9BaF705f08
var deployNew = false

func main() {
	// 1. 连接以太坊网络
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/xxxxxxxxxxx")
	if err != nil {
		log.Fatal("连接以太坊客户端失败:", err)
	}
	defer client.Close()

	// 2. 设置MetaMask私钥
	// * 需要测试的话 请自行添加密钥并且修改下方
	privateKey, err := crypto.HexToECDSA("xxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxxx")
	if err != nil {
		log.Fatal("私钥解析失败:", err)
	}

	// 3. 获取账户地址
	publicKey := privateKey.Public()
	publicKeyECDSA, ok := publicKey.(*ecdsa.PublicKey)
	if !ok {
		log.Fatal("公钥类型断言失败")
	}
	fromAddress := crypto.PubkeyToAddress(*publicKeyECDSA)
	fmt.Printf("账户地址: %s\n", fromAddress.Hex())

	// 4. 创建交易认证器
	chainID, err := client.NetworkID(context.Background())
	if err != nil {
		log.Fatal("获取链ID失败:", err)
	}

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal("创建交易认证器失败:", err)
	}

	// 设置Gas参数
	auth.GasLimit = uint64(2000000)
	auth.GasPrice = big.NewInt(2000000)

	// 5. 合约操作选择
	var contract *contracts.Contracts
	var contractAddress common.Address

	if deployNew {
		// 部署新合约
		contractAddress, contract, err = deployContract(auth, client)
		if err != nil {
			log.Fatal("合约部署失败:", err)
		}
	} else {
		// 连接已部署的合约
		contractAddress = common.HexToAddress("0x3cE0b6B9CB238B9382856ad1B8588F9BaF705f08") // 您已部署的合约地址

		// 先检查地址是否有合约代码
		code, err := client.CodeAt(context.Background(), contractAddress, nil)
		if err != nil {
			log.Fatal("检查合约代码失败:", err)
		}

		if len(code) == 0 {
			fmt.Printf("❌ 地址 %s 没有合约代码\n", contractAddress.Hex())
			fmt.Println("可能的原因:")
			fmt.Println("1. 合约地址错误")
			fmt.Println("2. 网络不匹配 (当前连接: Sepolia)")
			fmt.Println("3. 交易未确认")
			fmt.Println("\n解决方案:")
			fmt.Println("- 检查合约地址是否正确")
			fmt.Println("- 确认网络是否匹配")
			fmt.Println("- 或将 deployNew 设置为 true 重新部署")
			log.Fatal("合约连接失败: 地址无合约代码")
		} else {
			contract, err = contracts.NewContracts(contractAddress, client)
			if err != nil {
				log.Fatal("连接合约失败:", err)
			}
			fmt.Printf("✅ 连接到已部署合约: %s\n", contractAddress.Hex())
			fmt.Printf("合约代码长度: %d 字节\n", len(code))
		}
	}

	// 6. 调用合约方法
	fmt.Println("\n=== 开始调用合约方法 ===")
	err = callContractMethods(contract, auth, client)
	if err != nil {
		log.Fatal("调用合约失败:", err)
	}
}

// 部署合约函数
func deployContract(auth *bind.TransactOpts, client *ethclient.Client) (common.Address, *contracts.Contracts, error) {
	fmt.Println("正在部署Counter合约...")
	contractAddress, tx, contract, err := contracts.DeployContracts(auth, client)
	if err != nil {
		return common.Address{}, nil, fmt.Errorf("合约部署失败: %w", err)
	}

	fmt.Printf("部署交易哈希: %s\n", tx.Hash().Hex())

	// 等待交易确认
	receipt, err := bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return common.Address{}, nil, fmt.Errorf("等待交易确认失败: %w", err)
	}

	if receipt.Status == 0 {
		return common.Address{}, nil, fmt.Errorf("交易失败")
	}

	fmt.Printf("✅ 合约部署成功!\n")
	fmt.Printf("合约地址: %s\n", contractAddress.Hex())
	fmt.Printf("Gas使用量: %d\n", receipt.GasUsed)

	return contractAddress, contract, nil
}

// 调用合约方法的函数
func callContractMethods(contract *contracts.Contracts, auth *bind.TransactOpts, client *ethclient.Client) error {
	// 1. 获取初始计数（只读调用）
	initialCount, err := contract.GetCount(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("获取初始计数失败: %w", err)
	}
	fmt.Printf("初始计数: %s\n", initialCount.String())

	// 2. 获取合约所有者
	owner, err := contract.Owner(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("获取所有者失败: %w", err)
	}
	fmt.Printf("合约所有者: %s\n", owner.Hex())

	// 3. 增加计数（写入操作）
	fmt.Println("\n执行 increment()...")
	tx, err := contract.Increment(auth)
	if err != nil {
		return fmt.Errorf("增加计数失败: %w", err)
	}
	fmt.Printf("交易哈希: %s\n", tx.Hash().Hex())

	// 等待交易确认
	_, err = bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return fmt.Errorf("等待增加计数交易确认失败: %w", err)
	}

	// 4. 检查更新后的计数
	newCount, err := contract.GetCount(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("获取新计数失败: %w", err)
	}
	fmt.Printf("增加后计数: %s\n", newCount.String())

	// 5. 批量增加
	fmt.Println("\n执行 incrementBy(5)...")
	tx, err = contract.IncrementBy(auth, big.NewInt(5))
	if err != nil {
		return fmt.Errorf("批量增加失败: %w", err)
	}
	fmt.Printf("交易哈希: %s\n", tx.Hash().Hex())

	_, err = bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return fmt.Errorf("等待批量增加交易确认失败: %w", err)
	}

	// 6. 检查最终计数
	finalCount, err := contract.GetCount(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("获取最终计数失败: %w", err)
	}
	fmt.Printf("最终计数: %s\n", finalCount.String())

	// 7. 测试减少功能
	fmt.Println("\n执行 decrement()...")
	tx, err = contract.Decrement(auth)
	if err != nil {
		return fmt.Errorf("减少计数失败: %w", err)
	}

	_, err = bind.WaitMined(context.Background(), client, tx)
	if err != nil {
		return fmt.Errorf("等待减少计数交易确认失败: %w", err)
	}

	// 8. 最终状态
	lastCount, err := contract.GetCount(&bind.CallOpts{})
	if err != nil {
		return fmt.Errorf("获取最后计数失败: %w", err)
	}
	fmt.Printf("减少后计数: %s\n", lastCount.String())

	fmt.Println("\n✅ 所有操作完成!")
	return nil
}
