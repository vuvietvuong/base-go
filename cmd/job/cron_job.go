package main

import (
	"encoding/json"
	"fmt"
	"math/big"
	"os"

	"github.com/IBM/sarama"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/ethclient"
	"github.com/go-redis/redis"
	"github.com/robfig/cron/v3"

	"git.hblab.vn/hblab/blockchain/base-api-go/infra"
	"git.hblab.vn/hblab/blockchain/base-api-go/pkg/log_nft"
	"git.hblab.vn/hblab/blockchain/base-api-go/repository/cache"
)

type Message struct {
	BlockNumber uint64
	Index       uint
	Data        []byte
	Topics      []common.Hash
	Address     common.Address
}

func main() {
	fmt.Println("---- Cron log_nft get log NFT ----")
	redisClient := redisConnect()
	defer redisClient.Close()
	broker := os.Getenv("KAFKA_BROKERS")
	topic := os.Getenv("KAFKA_TOPIC")

	saramaCfg := sarama.NewConfig()
	saramaCfg.Producer.Return.Successes = true
	saramaCfg.Producer.RequiredAcks = sarama.WaitForAll
	saramaCfg.Producer.Retry.Max = 1
	producer, err := sarama.NewSyncProducer([]string{broker}, saramaCfg)
	defer producer.Close()
	if err != nil {
		panic(err)
	}

	blockRepo := cache.NewBlockRepository(redisClient)
	err = blockRepo.AddBlock(big.NewInt(1).Text(10))
	if err != nil {
		fmt.Println("Error add block id: ", err)
		return
	}

	etherClientUrl := os.Getenv("ETHER_CLIENT_URL")
	client, err := ethclient.Dial(etherClientUrl)
	if err != nil {
		panic(err)
	}

	contractAddr := os.Getenv("CONTRACT_ADDRESS")
	contractAddress := common.HexToAddress(contractAddr)

	c := cron.New()
	c.AddFunc("* * * * *", func() {
		blockId, err := blockRepo.GetBlock()
		fmt.Println("Block ID: ", blockId)
		if err != nil {
			fmt.Println("Error get block id: ", err)
			return
		}
		logs := log_nft.LogNFT(blockId, client, contractAddress)

		if len(logs) != 0 {
			for _, vLog := range logs {
				message := &Message{
					BlockNumber: vLog.BlockNumber,
					Index:       vLog.Index,
					Data:        vLog.Data,
					Topics:      vLog.Topics,
					Address:     vLog.Address,
				}
				jsonMessage, err := json.Marshal(message)
				if err != nil {
					fmt.Println("Error marshal message: ", err)
					return
				}
				msg := &sarama.ProducerMessage{
					Topic: topic,
					Value: sarama.StringEncoder(jsonMessage),
				}
				_, _, err = producer.SendMessage(msg)
				if err != nil {
					fmt.Println("Error send message: ", err)
					return
				}
			}
			blockId = big.NewInt(int64(logs[len(logs)-1].BlockNumber) + 1)
		}
		err = blockRepo.AddBlock(blockId.Text(10))
	})

	c.Start()
	select {}
}

func redisConnect() (redisClient *redis.Client) {
	redisClient = infra.RedisOpen()
	return
}
