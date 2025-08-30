# 账户状态存储模型

## 以太坊状态模型架构

```mermaid
graph TB
    %% 世界状态根
    subgraph "世界状态"
        STATE_ROOT[世界状态根 Root Hash]
    end
    
    %% 账户状态树
    subgraph "账户状态树 (State Trie)"
        TRIE_ROOT[状态树根节点]
        
        subgraph "Trie节点类型"
            FULL_NODE[Full Node<br/>16个分支节点]
            SHORT_NODE[Short Node<br/>压缩路径节点]
            LEAF_NODE[Leaf Node<br/>叶子节点]
        end
        
        subgraph "账户数据"
            ACCOUNT_1[账户 0x123...]
            ACCOUNT_2[账户 0x456...]
            ACCOUNT_3[账户 0x789...]
        end
    end
    
    %% 单个账户结构
    subgraph "账户状态结构"
        ACCOUNT_STATE[Account State]
        
        subgraph "账户字段"
            NONCE[Nonce<br/>交易计数器]
            BALANCE[Balance<br/>账户余额 Wei]
            STORAGE_ROOT[StorageRoot<br/>合约存储根]
            CODE_HASH[CodeHash<br/>合约代码哈希]
        end
    end
    
    %% 合约存储树
    subgraph "合约存储树 (Storage Trie)"
        STORAGE_TRIE[合约存储树]
        
        subgraph "存储槽"
            SLOT_0[存储槽 0]
            SLOT_1[存储槽 1]  
            SLOT_2[存储槽 2]
            SLOT_N[存储槽 N...]
        end
    end
    
    %% 合约代码存储
    subgraph "合约代码"
        CODE_STORAGE[代码存储]
        BYTECODE[字节码 Bytecode]
        CODE_SIZE[代码大小]
    end
    
    %% 数据库层
    subgraph "存储引擎"
        DB_INTERFACE[数据库接口]
        LEVELDB[LevelDB]
        CACHE[缓存层]
    end
    
    %% 连接关系
    STATE_ROOT --> TRIE_ROOT
    TRIE_ROOT --> FULL_NODE
    TRIE_ROOT --> SHORT_NODE
    SHORT_NODE --> LEAF_NODE
    
    LEAF_NODE --> ACCOUNT_1
    LEAF_NODE --> ACCOUNT_2  
    LEAF_NODE --> ACCOUNT_3
    
    ACCOUNT_1 --> ACCOUNT_STATE
    ACCOUNT_STATE --> NONCE
    ACCOUNT_STATE --> BALANCE
    ACCOUNT_STATE --> STORAGE_ROOT
    ACCOUNT_STATE --> CODE_HASH
    
    STORAGE_ROOT --> STORAGE_TRIE
    STORAGE_TRIE --> SLOT_0
    STORAGE_TRIE --> SLOT_1
    STORAGE_TRIE --> SLOT_2
    STORAGE_TRIE --> SLOT_N
    
    CODE_HASH --> CODE_STORAGE
    CODE_STORAGE --> BYTECODE
    CODE_STORAGE --> CODE_SIZE
    
    TRIE_ROOT --> DB_INTERFACE
    STORAGE_TRIE --> DB_INTERFACE
    CODE_STORAGE --> DB_INTERFACE
    
    DB_INTERFACE --> CACHE
    DB_INTERFACE --> LEVELDB
    
    %% 样式设置
    classDef worldState fill:#e8eaf6,stroke:#3f51b5,stroke-width:3px
    classDef stateTrie fill:#e3f2fd,stroke:#2196f3,stroke-width:2px
    classDef accountState fill:#e0f2f1,stroke:#4caf50,stroke-width:2px
    classDef storageTrie fill:#fff3e0,stroke:#ff9800,stroke-width:2px
    classDef codeStorage fill:#fce4ec,stroke:#e91e63,stroke-width:2px
    classDef database fill:#efebe9,stroke:#795548,stroke-width:2px
    
    class STATE_ROOT worldState
    class TRIE_ROOT,FULL_NODE,SHORT_NODE,LEAF_NODE,ACCOUNT_1,ACCOUNT_2,ACCOUNT_3 stateTrie
    class ACCOUNT_STATE,NONCE,BALANCE,STORAGE_ROOT,CODE_HASH accountState
    class STORAGE_TRIE,SLOT_0,SLOT_1,SLOT_2,SLOT_N storageTrie
    class CODE_STORAGE,BYTECODE,CODE_SIZE codeStorage
    class DB_INTERFACE,LEVELDB,CACHE database
```

## 存储模型详细说明

### 1. 世界状态根 (World State Root)

**概念**: 
- 整个以太坊网络状态的唯一哈希标识
- 任何状态变更都会导致根哈希改变
- 提供状态完整性验证能力

**特性**:
- 32字节哈希值
- 确定性计算
- 加密学安全保证

### 2. 状态树结构 (State Trie)

**Merkle Patricia Trie**:
- 结合了Merkle树和压缩前缀树的优点
- 支持高效的插入、删除、查询操作
- 提供加密学证明能力

**节点类型**:

| 节点类型 | 结构 | 用途 |
|---------|------|------|
| **Full Node** | [v0,v1,...,v15,value] | 包含16个分支的完整节点 |
| **Short Node** | [key,value] | 压缩路径的扩展/叶子节点 |
| **Hash Node** | hash | 指向其他节点的哈希引用 |

### 3. 账户状态结构

每个以太坊账户包含四个字段：

```
账户状态 = {
    nonce: 交易计数器,
    balance: 账户余额 (Wei),
    storageRoot: 合约存储根哈希,
    codeHash: 合约代码哈希
}
```

**字段说明**:
- **Nonce**: 防止重放攻击，确保交易唯一性
- **Balance**: 账户ETH余额，以Wei为单位
- **StorageRoot**: 合约存储状态树的根哈希
- **CodeHash**: 合约字节码的Keccak256哈希

### 4. 合约存储模型

**存储树特点**:
- 每个合约拥有独立的存储树
- 键值对存储：位置 → 值
- 支持任意大小的存储空间

**存储映射**:
```
存储位置 (256-bit) → 存储值 (256-bit)
```

**优化机制**:
- 空值压缩：零值不存储
- 路径压缩：连续路径合并
- 哈希引用：深层节点哈希化

### 5. 代码存储

**代码组织**:
- 合约字节码独立存储
- 通过代码哈希引用
- 支持代码共享和去重

**存储优化**:
- 相同代码只存储一份
- 代码不可变性保证
- 延迟加载机制

### 6. 数据访问模式

**读取路径**:
```
应用查询 → StateDB → Trie → Cache → LevelDB
```

**写入路径**:
```
状态变更 → Trie更新 → 批量写入 → 持久化
```

**缓存策略**:
- L1: 内存缓存 (热数据)
- L2: LRU缓存 (温数据)  
- L3: 磁盘存储 (冷数据)

## 性能特征

### 1. 时间复杂度

| 操作 | 复杂度 | 说明 |
|------|--------|------|
| 查询 | O(log n) | 树深度约6-8层 |
| 插入 | O(log n) | 需要更新路径上的节点 |
| 删除 | O(log n) | 可能触发节点合并 |
| 证明生成 | O(log n) | Merkle路径长度 |

### 2. 空间复杂度

**存储开销**:
- 账户数据: ~100字节/账户
- Trie节点: ~200字节/节点
- 代码存储: 实际字节码大小
- 索引开销: ~30% 额外空间

### 3. 优化机制

**状态剪枝**:
- 删除历史状态数据
- 保留最近N个状态根
- 减少存储空间占用

**快照机制**:
- 定期生成状态快照
- 加速状态查询和同步
- 支持并行访问

## 实际应用示例

### 1. 账户余额查询
```
查询地址: 0x123...
├── 计算地址哈希: keccak256(0x123...)  
├── 在状态树中查找路径
├── 读取账户状态
└── 返回balance字段
```

### 2. 合约存储读取
```
合约地址: 0x456...
存储位置: 0x01
├── 获取账户的storageRoot
├── 在存储树中查找位置0x01
├── 读取存储值
└── 返回结果
```

### 3. 状态证明验证
```
待证明数据: account balance
├── 获取Merkle路径 
├── 逐层验证哈希
├── 计算根哈希
└── 与已知状态根比较
```

这个存储模型确保了以太坊状态的完整性、一致性和可验证性，为去中心化网络提供了可靠的状态管理基础。
