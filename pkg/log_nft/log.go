package log_nft

import (
	"context"
	"math/big"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/ethclient"
)

func LogNFT(blockID *big.Int, client *ethclient.Client, contractAddress common.Address) []types.Log {
	query := ethereum.FilterQuery{
		FromBlock: blockID,
		ToBlock:   nil,
		Addresses: []common.Address{contractAddress},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Second)
	defer cancel()

	logs, err := client.FilterLogs(ctx, query)
	if err != nil {
		panic(err)
	}
	return logs
}
