package blockchain

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"time"
)

type Block struct {
	Index     int
	Timestamp string
	BPM       int
	Hash      string
	PrevHash  string
}

type Chain []Block

func NewGenesisBlock() Block {
	genesis := Block{
		Index:     0,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		BPM:       0,
		PrevHash:  "",
	}
	genesis.Hash = CalculateHash(genesis)
	return genesis
}

func CalculateHash(block Block) string {
	record := fmt.Sprintf("%d%s%d%s", block.Index, block.Timestamp, block.BPM, block.PrevHash)
	h := sha256.Sum256([]byte(record))
	return hex.EncodeToString(h[:])
}

func GenerateBlock(oldBlock Block, bpm int) (Block, error) {
	newBlock := Block{
		Index:     oldBlock.Index + 1,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
		BPM:       bpm,
		PrevHash:  oldBlock.Hash,
	}
	newBlock.Hash = CalculateHash(newBlock)
	return newBlock, nil
}

func IsBlockValid(newBlock, oldBlock Block) bool {
	if oldBlock.Index+1 != newBlock.Index {
		return false
	}

	if oldBlock.Hash != newBlock.PrevHash {
		return false
	}

	if CalculateHash(newBlock) != newBlock.Hash {
		return false
	}

	return true
}

func ReplaceChain(current, newBlocks Chain) Chain {
	if len(newBlocks) > len(current) {
		return newBlocks
	}
	return current
}

func ValidateChain(chain Chain) bool {
	if len(chain) == 0 {
		return false
	}

	for i := 1; i < len(chain); i++ {
		if !IsBlockValid(chain[i], chain[i-1]) {
			return false
		}
	}

	return true
}
