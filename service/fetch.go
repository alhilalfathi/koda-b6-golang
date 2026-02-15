package service

import (
	"encoding/json"
	"io"
	"net/http"

	"koda-b6-golang/model"
)

func FetchProducts(url string) []model.Product {
	resp, err := http.Get(url)
	if err != nil {
		panic("Gagal mengambil data dari server")
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		panic("Gagal membaca response body")
	}

	var products []model.Product
	err = json.Unmarshal(body, &products)
	if err != nil {
		panic("Gagal parsing JSON")
	}

	return products
}
