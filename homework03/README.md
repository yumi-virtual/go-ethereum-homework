Go-Ethereum 核心功能与架构设计研究作业
作业目的
通过本作业深入理解以太坊参考实现 Go-Ethereum（Geth）的设计哲学，掌握区块链核心组件的实现原理

任务分解
理论分析（40%）
阐述Geth在以太坊生态中的定位
解析核心模块交互关系：
区块链同步协议（eth/62,eth/63）
交易池管理与Gas机制
EVM执行环境构建
共识算法实现（Ethash/POS）
架构设计（30%）
绘制分层架构图（需包含以下层级）：
[P2P网络层]->[区块链协议层]->[状态存储层]->[EVM执行层]
2. 说明各层关键模块：
- les（轻节点协议）
- trie（默克尔树实现）
- core/types（区块数据结构）

实践验证（30%）
1. 编译并运行Geth节点
   make geth
   ./build/bin/geth --dev --http
2. 通过控制台验证功能：
> eth.blockNumber // 查看区块高度
> miner.start()   // 启动挖矿

通过源码分析、模块调试和系统设计三个维度，增强区块链底层开发能力。需要特别注意P2P网络层的kademlia协议实现和状态数据库的MPT树结构。




任务分解
理论分析（40%）

1、阐述Geth在以太坊生态中的定位
```
Go-Ethereum（简称 Geth）是由 Ethereum Foundation 主导开发的官方客户端之一，是以太坊最主流的实现。
核心定位：
全节点客户端（Full Node）
维护完整区块链数据
验证所有交易和区块
协议实现者
实现以太坊网络协议（eth/66 等）
执行引擎（Execution Client）
在 The Merge 之后，负责：
交易执行
状态转换
与共识客户端（如 Prysm）配合
一句话总结：
👉 Geth = 以太坊的“执行层核心 + 网络节点实现”
```

2、解析核心模块交互关系：
  区块链同步协议（eth/62,eth/63）
  交易池管理与Gas机制
  EVM执行环境构建
  共识算法实现（Ethash/POS）
```
（1）区块链同步协议（eth/62, eth/63）
作用：
用于节点之间同步区块数据
关键流程：
1、节点通过 P2P 建立连接
2、使用 eth 协议交换：
    区块头（Headers）
    区块体（Bodies）
    状态数据（State）
两个版本区别：
协议版本	特点
eth/62	基础区块同步
eth/63	支持状态同步（fast sync）
核心模块：
eth/downloader
p2p
eth/protocols/eth
同步模式：
Full Sync
Fast Sync
Snap Sync（当前主流）

（2）交易池管理与 Gas 机制
交易池（TxPool）
模块路径：
core/txpool
功能：
存储未上链交易
按 GasPrice 排序
防止垃圾交易
关键逻辑：
用户发送交易 → TxPool → 按 Gas 排序 → 矿工选择打包
Gas 机制：
Gas = 计算资源计费单位
防止：
死循环
网络滥用

关键参数：
参数	作用
Gas Limit	最大消耗
Gas Price	单价
Base Fee	EIP-1559 引入


（3）EVM 执行环境构建
Ethereum Virtual Machine 是 Geth 的核心执行引擎。
模块路径：
core/vm
执行流程：
解析交易
创建执行上下文（Context）
执行字节码
更新状态树
核心组件：
Interpreter（解释器）
Stack（栈）
Memory（内存）
Storage（存储）
状态转换：
StateDB → 执行交易 → 新状态


（4）共识算法实现（Ethash / POS）
① Ethash（PoW）
旧版本以太坊使用
模块：
consensus/ethash
特点：
抗 ASIC
需要大量计算
② PoS（权益证明）
Proof of Stake
在 The Merge 后：
Geth 不再负责共识
只负责执行层
共识由：
Beacon Chain 客户端完成
架构变化：
Geth（执行层） ← Engine API → 共识客户端

```

架构设计（30%）
绘制分层架构图（需包含以下层级）：

1、[P2P网络层]->[区块链协议层]->[状态存储层]->[EVM执行层]
```  
+------------------------+
|      P2P网络层         |
| (devp2p / Kademlia)    |
+------------------------+
            ↓
+------------------------+
|   区块链协议层         |
| (eth协议 / 同步逻辑)   |
+------------------------+
            ↓
+------------------------+
|   状态存储层           |
| (LevelDB + MPT Trie)   |
+------------------------+
            ↓
+------------------------+
|   EVM执行层            |
| (交易执行 / 状态转换)  |
+------------------------+

```

2. 说明各层关键模块：
- les（轻节点协议）
- trie（默克尔树实现）
- core/types（区块数据结构）
``` 
（1）P2P 网络层
模块路径：
p2p/
核心协议：
Kademlia
功能：
节点发现
路由表维护
数据广播
特点：
基于 XOR 距离
高效查找节点


（2）区块链协议层
模块：
eth/
les/
les（Light Client）
Light Ethereum Subprotocol
作用：
支持轻节点
只下载必要数据


（3）状态存储层
模块路径：
trie/
core/state/
核心结构：
Merkle Patricia Trie（MPT）
特点：
哈希树结构
支持：
快速验证
状态回溯
存储引擎：
LevelDB

（4）EVM 执行层
模块：
core/vm/
功能：
执行智能合约
状态转换函数（STF）


（5）数据结构（core/types）
模块：
core/types
定义：
Block
Header
Transaction
Receipt

```


实践验证（30%）

1. 编译并运行Geth节点
   make geth
   ./build/bin/geth --dev --http
2. 通过控制台验证功能：
> eth.blockNumber // 查看区块高度
> miner.start()   // 启动挖矿

通过源码分析、模块调试和系统设计三个维度，增强区块链底层开发能力。
需要特别注意P2P网络层的kademlia协议实现和状态数据库的MPT树结构。
