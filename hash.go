package main

import(
	"crypto/md5"
	"encoding/hex"
)

func generateHash(url string) string{

	hash := md5.Sum([]byte(url))
	hashUrl := hex.EncodeToString(hash[:])

	return hashUrl[:6]
}