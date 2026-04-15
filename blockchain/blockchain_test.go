package blockchain

import (
	"testing"
)

func TestCalculateHash(t *testing.T) {
	block := Block{Index: 1, Timestamp: "2026-04-15T00:00:00Z", BPM: 72, PrevHash: "prev"}
	hash1 := CalculateHash(block)
	hash2 := CalculateHash(block)

	if hash1 == "" {
		t.Fatal("expected non-empty hash")
	}

	if hash1 != hash2 {
		t.Fatalf("expected consistent hash, got %q and %q", hash1, hash2)
	}
}

func TestGenerateBlock(t *testing.T) {
	genesis := NewGenesisBlock()
	block, err := GenerateBlock(genesis, 55)
	if err != nil {
		t.Fatal(err)
	}

	if block.Index != genesis.Index+1 {
		t.Fatalf("expected index %d, got %d", genesis.Index+1, block.Index)
	}

	if block.PrevHash != genesis.Hash {
		t.Fatalf("expected prev hash %q, got %q", genesis.Hash, block.PrevHash)
	}

	if block.BPM != 55 {
		t.Fatalf("expected BPM 55, got %d", block.BPM)
	}
}

func TestIsBlockValid(t *testing.T) {
	genesis := NewGenesisBlock()
	block, _ := GenerateBlock(genesis, 45)

	if !IsBlockValid(block, genesis) {
		t.Fatal("expected block to be valid")
	}

	block.Index = 100
	if IsBlockValid(block, genesis) {
		t.Fatal("expected block to be invalid because of wrong index")
	}
}

func TestValidateChain(t *testing.T) {
	chain := Chain{NewGenesisBlock()}
	block, _ := GenerateBlock(chain[0], 60)
	chain = append(chain, block)

	if !ValidateChain(chain) {
		t.Fatal("expected valid chain")
	}

	chain[1].Index = 99
	if ValidateChain(chain) {
		t.Fatal("expected tampered chain to be invalid")
	}
}

func TestReplaceChain(t *testing.T) {
	current := Chain{NewGenesisBlock()}
	newBlock, _ := GenerateBlock(current[0], 30)
	longer := append(current, newBlock)

	replaced := ReplaceChain(current, longer)
	if len(replaced) != len(longer) {
		t.Fatalf("expected chain length %d, got %d", len(longer), len(replaced))
	}

	shorter := Chain{current[0]}
	replaced = ReplaceChain(longer, shorter)
	if len(replaced) != len(longer) {
		t.Fatalf("expected current chain to remain, got length %d", len(replaced))
	}
}
