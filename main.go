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

	final := make([]string, len(traits.Traits))

	for i, t := range traits.Traits {
		hash, err := blake2b.New(64, []byte(Key))
		if err != nil {
			log.Fatal("Could not create blake2b hasher", err)
		}

		hash.Write([]byte(t))
		bs := hash.Sum(nil)

		fmt.Println(t)
		fmt.Printf("%x\n", bs)
		fmt.Println()
		final[i] = fmt.Sprintf("%x", bs)
	}

	jsonData, err := json.Marshal(final)
	if err != nil {
		log.Fatalf("error marshaling json: %v", err)
	}

	fmt.Println("Final")
	fmt.Println("======")
	fmt.Println(string(jsonData))
	fmt.Println()
}
