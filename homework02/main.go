package main

import (
"context"
"fmt"
"log"
"math/big"

"homework02/counter"

"github.com/ethereum/go-ethereum/common"
"github.com/ethereum/go-ethereum/ethclient"
"github.com/ethereum/go-ethereum/accounts/abi/bind"
"github.com/ethereum/go-ethereum/crypto"
)

func main() {
	// 1️⃣ 连接 Sepolia（换成你的 Infura）
	client, err := ethclient.Dial("https://sepolia.infura.io/v3/c48f1689bee8472b8e9db2efe1651113")
	if err != nil {
		log.Fatal(err)
	}

	// 2️⃣ 私钥（⚠️ 换成你自己的）
	privateKey, err := crypto.HexToECDSA("65a3bc435fcf578eac7ed4a51e1885d21ea10781821a8d752325d6d33d368cee")
	if err != nil {
		log.Fatal(err)
	}

	// 3️⃣ 获取地址
	fromAddress := crypto.PubkeyToAddress(privateKey.PublicKey)

	// 4️⃣ nonce
	nonce, err := client.PendingNonceAt(context.Background(), fromAddress)
	if err != nil {
		log.Fatal(err)
	}

	// 5️⃣ gas price
	gasPrice, err := client.SuggestGasPrice(context.Background())
	if err != nil {
		log.Fatal(err)
	}

	// 6️⃣ chainID（Sepolia = 11155111）
	chainID := big.NewInt(11155111)

	auth, err := bind.NewKeyedTransactorWithChainID(privateKey, chainID)
	if err != nil {
		log.Fatal(err)
	}

	auth.Nonce = big.NewInt(int64(nonce))
	auth.Value = big.NewInt(0) // 不发送 ETH
	auth.GasLimit = uint64(300000)
	auth.GasPrice = gasPrice

	// 7️⃣ 合约地址（换成你的）
	contractAddress := common.HexToAddress("0xcaB53E6FDe7194BA283B6049cb7069d185151Af0")

	// 8️⃣ 实例化合约
	instance, err := counter.NewCounter(contractAddress, client)
	if err != nil {
		log.Fatal(err)
	}

	// ===========================
	// 📌 读取当前 count
	count, err := instance.Get(&bind.CallOpts{})
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("当前 count:", count)

	// ===========================
	// 📌 调用 increment（发送交易）
	tx, err := instance.Increment(auth)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("交易已发送:", tx.Hash().Hex())
}