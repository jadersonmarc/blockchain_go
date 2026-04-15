package main

import (
	"bufio"
	"encoding/json"
	"io"
	"log"
	"net"
	"os"
	"strconv"
	"sync"
	"time"

	"github.com/jadersonmarc/blockchain_go/blockchain"
	"github.com/joho/godotenv"
)

const defaultAddr = ":9000"

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("warning: could not load .env file: %v", err)
	}

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = defaultAddr
	}

	chain := blockchain.Chain{blockchain.NewGenesisBlock()}
	chainMutex := &sync.Mutex{}
	log.Printf("genesis block created: %v", chain[0])

	listener, err := net.Listen("tcp", addr)
	if err != nil {
		log.Fatal(err)
	}
	defer listener.Close()

	for {
		conn, err := listener.Accept()
		if err != nil {
			log.Printf("accept error: %v", err)
			continue
		}
		go handleConn(conn, &chain, chainMutex)
	}
}

func handleConn(conn net.Conn, chain *blockchain.Chain, mutex *sync.Mutex) {
	defer conn.Close()

	io.WriteString(conn, "Enter a new BPM:")
	scanner := bufio.NewScanner(conn)
	done := make(chan struct{})

	go func() {
		defer close(done)
		for scanner.Scan() {
			bpm, err := strconv.Atoi(scanner.Text())
			if err != nil {
				log.Printf("%q is not a number: %v", scanner.Text(), err)
				io.WriteString(conn, "\nEnter a new BPM:")
				continue
			}

			mutex.Lock()
			lastBlock := (*chain)[len(*chain)-1]
			mutex.Unlock()

			newBlock, err := blockchain.GenerateBlock(lastBlock, bpm)
			if err != nil {
				log.Printf("generate block error: %v", err)
				continue
			}

			if blockchain.IsBlockValid(newBlock, lastBlock) {
				mutex.Lock()
				*chain = append(*chain, newBlock)
				mutex.Unlock()
				log.Printf("added block %d", newBlock.Index)
			}

			io.WriteString(conn, "\nEnter a new BPM:")
		}
	}()

	go func() {
		for {
			select {
			case <-done:
				return
			case <-time.After(30 * time.Second):
				mutex.Lock()
				snapshot := append(blockchain.Chain(nil), (*chain)...)
				mutex.Unlock()

				output, err := json.Marshal(snapshot)
				if err != nil {
					log.Printf("marshal error: %v", err)
					return
				}
				io.WriteString(conn, string(output))
			}
		}
	}()

	<-done
}
