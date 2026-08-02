/* package main

import(
	"os"
 	"encoding/json"
)

const filename = "links.json"

func loadLinks() map[string]string{
 	store := make(map[string] string)

 	file, err := os.ReadFile(filename)
 	if err != nil{
 		return store
	}

	json.Unmarshal(file, &store)
 	return store
}

func saveLinks(store map[string]string) error{
 	data, err := json.MarshalIndent(store, "", " ")
 	if err != nil{
 		return err
 	}

 	return os.WriteFile(filename, data, 0644)
 } */
// на случай если не хотим использовать Redis


package main

import(
	"context"
	"github.com/redis/go-redis/v9"
)

var rdb *redis.Client

var ctx = context.Background()

func initRedis(){
	rdb = redis.NewClient(&redis.Options{
		Addr: "redis-db:6379", // Имя БД в Docker-compose
		Password: "", // По умолчанию пароля нет
		DB: 0, // Испоьзуем БД по умолчанию
	})
}

func loadLinks() map[string]string{
	links, err := rdb.HGetAll(ctx, "urls").Result()
	if err != nil{
		return make(map[string]string)
	}

	return links
}

func saveLinks(store map[string]string) error{
	err := rdb.HSet(ctx, "urls", store).Err()
	return err
}
