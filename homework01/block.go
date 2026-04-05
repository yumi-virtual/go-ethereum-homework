package main

import (
"context"
"fmt"
"log"
"math/big"

"github.com/ethereum/go-ethereum/ethclient"
)

func main() {
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/xxxx")
	if err != nil {
		log.Fatal(err)
	}

	// 查询区块号（比如最新区块）
	blockNumber, err := client.BlockNumber(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	block, err := client.BlockByNumber(context.Background(), big.NewInt(int64(blockNumber)))
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("区块号:", block.Number().Uint64())
	fmt.Println("区块哈希:", block.Hash().Hex())
	fmt.Println("时间戳:", block.Time())
	fmt.Println("交易数量:", len(block.Transactions()))
}
