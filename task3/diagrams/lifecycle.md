# Geth功能架构生命周期图

## 节点完整生命周期流程

```mermaid
graph TD
    %% 启动阶段
    subgraph "启动阶段 (Startup)"
        START[节点启动]
        LOAD_CONFIG[加载配置文件]
        INIT_DB[初始化数据库]
        LOAD_GENESIS[加载创世块]
        INIT_MODULES[初始化核心模块]
    end
    
    %% 网络连接阶段
    subgraph "网络连接阶段 (Network)"
        START_P2P[启动P2P服务]
        DISCOVER_PEERS[节点发现]
        ESTABLISH_CONN[建立连接]
        HANDSHAKE[协议握手]
        PEER_SYNC[对等节点同步]
    end
    
    %% 同步阶段
    subgraph "区块链同步阶段 (Sync)"
        CHECK_STATE[检查本地状态]
        SYNC_MODE{选择同步模式}
        FULL_SYNC[完整同步]
        FAST_SYNC[快速同步]
        SNAP_SYNC[快照同步]
        SYNC_COMPLETE[同步完成]
    end
    
    %% 运行阶段
    subgraph "正常运行阶段 (Runtime)"
        LISTEN_RPC[启动RPC服务]
        ACCEPT_TX[接收交易]
        VALIDATE_TX[验证交易]
        TXPOOL_MANAGE[交易池管理]
        
        subgraph "挖矿流程"
            START_MINING[开始挖矿]
            SELECT_TX[选择交易]
            BUILD_BLOCK[构建区块]
            EXECUTE_BLOCK[执行区块]
            SEAL_BLOCK[密封区块]
        end
        
        subgraph "区块处理"
            RECEIVE_BLOCK[接收新区块]
            VERIFY_BLOCK[验证区块]
            APPLY_STATE[应用状态变更]
            BROADCAST[广播区块]
        end
    end
    
    %% 维护阶段
    subgraph "维护阶段 (Maintenance)"
        GC_CYCLE[垃圾回收]
        COMPACT_DB[数据库压缩]
        PEER_MANAGE[节点管理]
        LOG_ROTATE[日志轮转]
    end
    
    %% 关闭阶段
    subgraph "关闭阶段 (Shutdown)"
        STOP_SIGNAL[接收停止信号]
        STOP_MINING[停止挖矿]
        CLOSE_RPC[关闭RPC服务]
        CLOSE_P2P[关闭P2P连接]
        FLUSH_DB[刷新数据库]
        CLEANUP[清理资源]
        EXIT[节点退出]
    end
    
    %% 主流程连接
    START --> LOAD_CONFIG
    LOAD_CONFIG --> INIT_DB
    INIT_DB --> LOAD_GENESIS
    LOAD_GENESIS --> INIT_MODULES
    
    INIT_MODULES --> START_P2P
    START_P2P --> DISCOVER_PEERS
    DISCOVER_PEERS --> ESTABLISH_CONN
    ESTABLISH_CONN --> HANDSHAKE
    HANDSHAKE --> PEER_SYNC
    
    PEER_SYNC --> CHECK_STATE
    CHECK_STATE --> SYNC_MODE
    SYNC_MODE -->|完整历史| FULL_SYNC
    SYNC_MODE -->|快速同步| FAST_SYNC
    SYNC_MODE -->|最新状态| SNAP_SYNC
    FULL_SYNC --> SYNC_COMPLETE
    FAST_SYNC --> SYNC_COMPLETE
    SNAP_SYNC --> SYNC_COMPLETE
    
    SYNC_COMPLETE --> LISTEN_RPC
    LISTEN_RPC --> ACCEPT_TX
    ACCEPT_TX --> VALIDATE_TX
    VALIDATE_TX --> TXPOOL_MANAGE
    
    %% 挖矿流程
    TXPOOL_MANAGE --> START_MINING
    START_MINING --> SELECT_TX
    SELECT_TX --> BUILD_BLOCK
    BUILD_BLOCK --> EXECUTE_BLOCK
    EXECUTE_BLOCK --> SEAL_BLOCK
    SEAL_BLOCK --> BROADCAST
    
    %% 区块接收流程
    PEER_SYNC --> RECEIVE_BLOCK
    RECEIVE_BLOCK --> VERIFY_BLOCK
    VERIFY_BLOCK --> APPLY_STATE
    APPLY_STATE --> BROADCAST
    
    %% 循环和维护
    BROADCAST -.->|继续挖矿| SELECT_TX
    APPLY_STATE -.->|等待新交易| ACCEPT_TX
    
    LISTEN_RPC -.->|定期维护| GC_CYCLE
    GC_CYCLE --> COMPACT_DB
    COMPACT_DB --> PEER_MANAGE
    PEER_MANAGE --> LOG_ROTATE
    LOG_ROTATE -.->|返回运行| LISTEN_RPC
    
    %% 关闭流程
    LISTEN_RPC -.->|收到信号| STOP_SIGNAL
    START_MINING -.->|收到信号| STOP_SIGNAL
    STOP_SIGNAL --> STOP_MINING
    STOP_MINING --> CLOSE_RPC
    CLOSE_RPC --> CLOSE_P2P
    CLOSE_P2P --> FLUSH_DB
    FLUSH_DB --> CLEANUP
    CLEANUP --> EXIT
    
    %% 样式设置
    classDef startup fill:#e3f2fd,stroke:#1976d2,stroke-width:2px
    classDef network fill:#e8f5e8,stroke:#388e3c,stroke-width:2px
    classDef sync fill:#fff3e0,stroke:#f57c00,stroke-width:2px
    classDef runtime fill:#f3e5f5,stroke:#7b1fa2,stroke-width:2px
    classDef mining fill:#fce4ec,stroke:#c2185b,stroke-width:2px
    classDef maintenance fill:#e0f2f1,stroke:#00695c,stroke-width:2px
    classDef shutdown fill:#ffebee,stroke:#d32f2f,stroke-width:2px
    classDef decision fill:#fff9c4,stroke:#f9a825,stroke-width:3px
    
    class START,LOAD_CONFIG,INIT_DB,LOAD_GENESIS,INIT_MODULES startup
    class START_P2P,DISCOVER_PEERS,ESTABLISH_CONN,HANDSHAKE,PEER_SYNC network
    class CHECK_STATE,FULL_SYNC,FAST_SYNC,SNAP_SYNC,SYNC_COMPLETE sync
    class LISTEN_RPC,ACCEPT_TX,VALIDATE_TX,TXPOOL_MANAGE,RECEIVE_BLOCK,VERIFY_BLOCK,APPLY_STATE,BROADCAST runtime
    class START_MINING,SELECT_TX,BUILD_BLOCK,EXECUTE_BLOCK,SEAL_BLOCK mining
    class GC_CYCLE,COMPACT_DB,PEER_MANAGE,LOG_ROTATE maintenance
    class STOP_SIGNAL,STOP_MINING,CLOSE_RPC,CLOSE_P2P,FLUSH_DB,CLEANUP,EXIT shutdown
    class SYNC_MODE decision
```

## 生命周期阶段详解

### 1. 启动阶段 (Startup Phase)

**持续时间**: 10-30秒

**关键步骤**:
- **配置加载**: 读取命令行参数和配置文件
- **数据库初始化**: 打开LevelDB，检查数据完整性
- **创世块验证**: 确保本地创世块与网络一致
- **模块初始化**: 启动核心模块(txpool, miner, consensus等)

**可能的问题**:
- 配置文件错误
- 数据库损坏
- 磁盘空间不足

### 2. 网络连接阶段 (Network Phase)

**持续时间**: 30-60秒

**关键步骤**:
- **P2P服务启动**: 监听网络端口
- **节点发现**: 通过DHT/DNS发现对等节点
- **连接建立**: 与发现的节点建立TCP连接
- **协议握手**: 交换网络ID、创世块等信息

**网络拓扑建立**:
```
本地节点 ←→ 引导节点 ←→ 网络节点群
    ↓
  建立对等连接池
```

### 3. 区块链同步阶段 (Sync Phase)

**持续时间**: 几分钟到几小时(取决于同步模式)

**同步模式选择**:

| 模式 | 时间 | 存储 | 安全性 | 适用场景 |
|------|------|------|--------|----------|
| Full Sync | 很长 | 最大 | 最高 | 归档节点 |
| Fast Sync | 中等 | 中等 | 高 | 全节点 |
| Snap Sync | 最短 | 最小 | 中等 | 快速启动 |

**同步流程**:
```
检查本地状态 → 选择同步模式 → 下载数据 → 验证数据 → 应用状态
```

### 4. 正常运行阶段 (Runtime Phase)

**持续时间**: 节点运行期间

**并发处理**:
```
RPC服务 ←→ 交易处理 ←→ 区块处理
   ↑            ↑           ↑
   └─── 用户请求  └─ 交易池   └─ P2P网络
```

**关键指标**:
- TPS (Transactions Per Second)
- 内存使用率
- 网络带宽
- 磁盘I/O

### 5. 挖矿生命周期 (Mining Lifecycle)

```mermaid
graph LR
    A[监听交易] --> B[选择交易]
    B --> C[构建区块]
    C --> D[执行交易]
    D --> E[计算PoW/签名]
    E --> F[广播区块]
    F --> A
    
    G[接收新区块] --> H[停止当前挖矿]
    H --> A
```

### 6. 维护阶段 (Maintenance Phase)

**定期任务**:
- **垃圾回收**: 每5分钟清理内存
- **数据库压缩**: 每小时压缩LevelDB
- **节点管理**: 定期评估和替换低质量节点
- **日志轮转**: 防止日志文件过大

### 7. 关闭阶段 (Shutdown Phase)

**优雅关闭流程**:
```
信号接收 → 停止挖矿 → 关闭RPC → 断开P2P → 刷新数据 → 退出
```

**关闭超时**: 通常30秒内完成

## 状态转换图

```mermaid
stateDiagram-v2
    [*] --> Starting
    Starting --> Connecting: 初始化完成
    Connecting --> Syncing: 网络连接建立
    Syncing --> Running: 同步完成
    Running --> Maintaining: 定期维护
    Maintaining --> Running: 维护完成
    Running --> Stopping: 收到停止信号
    Stopping --> [*]: 清理完成
    
    Syncing --> Stopping: 同步失败/用户中断
    Connecting --> Stopping: 网络连接失败
```

## 性能监控点

### 启动性能
- 配置加载时间: <1秒
- 数据库打开时间: 1-5秒
- 模块初始化时间: 2-10秒

### 运行性能
- RPC响应时间: <100ms
- 交易验证时间: <10ms
- 区块处理时间: 100ms-2秒
- 内存使用: 512MB-2GB

### 网络性能
- 节点连接数: 5-50个
- 数据同步速度: 1-10MB/s
- 区块传播延迟: <3秒

## 故障恢复机制

**自动恢复**:
- 网络连接断开 → 自动重连
- 对等节点失联 → 寻找新节点
- 数据损坏 → 回滚到最近检查点

**手动恢复**:
- 完全重新同步
- 数据库重建
- 配置重置

这个生命周期图展示了Geth节点从启动到关闭的完整过程，帮助理解各个阶段的职责和相互关系。
