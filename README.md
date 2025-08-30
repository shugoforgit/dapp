# DApp 作业项目

这是一个包含多个以太坊DApp作业的Go项目。

## 项目结构

```
dapp/
├── go.mod                  # Go模块文件
├── go.sum                  # 依赖锁定文件
├── main.go                 # 主入口文件，用于选择运行哪个作业
├── task1/                  # 第一个作业
│   ├── main.go            # Task 1 主程序
│   └── README.md          # Task 1 说明文档
├── task2/                  # 第二个作业
│   ├── main.go            # Task 2 主程序
│   └── README.md          # Task 2 说明文档
├── common/                 # 公共工具包
│   └── utils.go           # 以太坊相关工具函数
└── README.md              # 项目说明文档
```

## 快速开始

### 1. 安装依赖
```bash
go mod tidy
```

### 2. 运行作业

#### 方式一：使用主入口
```bash
# 运行Task 1
go run main.go task1

# 运行Task 2
go run main.go task2
```

#### 方式二：直接运行
```bash
# 运行Task 1
go run task1/main.go

# 运行Task 2
go run task2/main.go
```

## 作业列表

- **Task 1**: [任务描述](task1/README.md)
- **Task 2**: [任务描述](task2/README.md)

## 公共工具

`common/utils.go` 包含了以下常用的以太坊操作函数：

- `ConnectToEthereum(url string)` - 连接到以太坊网络
- `GetLatestBlockNumber(client)` - 获取最新区块号
- `GetBalance(client, address)` - 获取地址余额
- `WeiToEther(wei)` - Wei转Ether
- `EtherToWei(ether)` - Ether转Wei

## 开发注意事项

1. 所有作业共享同一个 `go.mod` 文件，避免重复安装依赖
2. 使用 `common` 包中的工具函数来避免重复代码
3. 每个作业都有独立的 `README.md` 文件来记录具体要求和实现思路
4. 测试网络使用 Sepolia，确保有足够的测试ETH

## 依赖包

- `github.com/ethereum/go-ethereum` - 以太坊Go客户端库
