// gopass generates cryptographically secure random passwords.
package main

import (
	"crypto/rand"
	"flag"
	"fmt"
	"math/big"
	"os"
)

const (
	lower   = "abcdefghijklmnopqrstuvwxyz"
	upper   = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	digits  = "0123456789"
	symbols = "!@#$%^&*()-_=+[]{}"
)

func pick(set string) (byte, error) {
	i, err := rand.Int(rand.Reader, big.NewInt(int64(len(set))))
	if err != nil {
		return 0, err
	}
	return set[i.Int64()], nil
}

func main() {
	length := flag.Int("l", 16, "password length")
	count := flag.Int("n", 1, "number of passwords")
	noSym := flag.Bool("no-symbols", false, "exclude symbols")
	flag.Parse()

	set := lower + upper + digits
	if !*noSym {
		set += symbols
	}

	for i := 0; i < *count; i++ {
		pw := make([]byte, *length)
		for j := range pw {
			c, err := pick(set)
			if err != nil {
				fmt.Fprintln(os.Stderr, "gopass:", err)
				os.Exit(1)
			}
			pw[j] = c
		}
		fmt.Println(string(pw))
	}
}
