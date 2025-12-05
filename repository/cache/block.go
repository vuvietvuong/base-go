package cache

import (
	"fmt"
	"math/big"

	"github.com/go-redis/redis"
)

type Block struct {
	BlockID big.Int `json:"block_id"`
}

type BlockRepository struct {
	Client *redis.Client
}

func NewBlockRepository(client *redis.Client) *BlockRepository {
	return &BlockRepository{
		Client: client,
	}
}

func (repo *BlockRepository) AddBlock(blockID string) error {
	key := "block"
	if err := repo.Client.Set(key, blockID, 0).Err(); err != nil {
		return err
	}
	return nil
}

func (repo *BlockRepository) GetBlock() (*big.Int, error) {
	key := "block"
	blockID, err := repo.Client.Get(key).Result()
	if err != nil {
		return nil, err
	}
	num := new(big.Int)
	num, success := num.SetString(blockID, 10)
	if !success {
		fmt.Println("Failed to parse big.Int from string")
		return nil, nil
	}
	return num, nil
}
