package main

import (
	"encoding/json"
	"fmt"
	"log"
	"os"

	"golang.org/x/crypto/blake2b"
)

type Traits struct {
	Traits []string `json:"traits"`
}

const Key = "Close-ca3a9960"

func main() {
	fmt.Println("vim-go")
	data, err := os.ReadFile("traits.json")
	if err != nil {
		log.Fatal("Could not real file", err)
	}
	var traits Traits
	err = json.Unmarshal([]byte(data), &traits)
	log.Printf("%#v", traits)

	hash := blake2b.New(64, Key)
}
