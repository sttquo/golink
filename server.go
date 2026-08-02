package main

import (
	"fmt"
	"net/http"
	"encoding/json"
	"time"
)

type ShortenRequest struct{
	URL string `json:"url"`
}

type ShortenResponse struct{
	Hash string `json:"hash"`
}

func shortenHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodPost{
		http.Error(w, "Метод не добавлен", http.StatusMethodNotAllowed)
		return
	}

	var req ShortenRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil{
		http.Error(w, "Некорректный JSON-запрос", http.StatusBadRequest)
		return
	}

	if req.URL == ""{
		http.Error(w, "Поле 'url' не может быть пустым", http.StatusBadRequest)
		return
	}

	longUrl := req.URL

	urlStore := loadLinks()

	hash := generateHash(longUrl)

	for{
		if _, exists := urlStore[hash]; ! exists{
			break
		}

		hash = generateHash(longUrl + time.Now().String())
	}
	urlStore[hash] = longUrl

	err = saveLinks(urlStore)
	if err != nil{
		fmt.Println("Ошибка сохранения файла")
	 	return
 	}

	w.Header().Set("Content-Type", "application/json")
	resp := ShortenResponse{Hash: hash}
	json.NewEncoder(w).Encode(resp)
}

func listLinksHandler(w http.ResponseWriter, r *http.Request){
	if r.Method != http.MethodGet{
		http.Error(w, "Метод не добавлен", http.StatusMethodNotAllowed)
		return
	}

	urlStore := loadLinks()
	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(urlStore)

}

func startServer(){
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request){
		path := r.URL.Path
		if path[1:] == ""{
			fmt.Fprintln(w, "Здравствуйте! Это веб, который хэширует URL!")
			return
		}else{
			urlStore := loadLinks()
			hash := path[1:]

			origUrl, exists := urlStore[hash]
			if exists{
	 			http.Redirect(w, r, origUrl, http.StatusFound)
	 		}else{
	 			http.Error(w, "Ссылка не найдена", http.StatusNotFound)
	 		}
		}
	})

	http.HandleFunc("/shorten", shortenHandler)

	http.HandleFunc("/links", listLinksHandler)

	fmt.Println("Сервер запущен на http://localhost:8080")

	http.ListenAndServe(":8080",nil)
}

