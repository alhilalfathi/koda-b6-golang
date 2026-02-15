package main

import (
	"fmt"

	"koda-b6-golang/handler"
	"koda-b6-golang/service"
)

func main() {

	defer func() {
		if r := recover(); r != nil {
			fmt.Println("Error:", r)
		}
	}()

	url := "https://raw.githubusercontent.com/alhilalfathi/koda-b6-weekly1/refs/heads/main/data%20produk/data.json"

	products := service.FetchProducts(url)

	handler.Start(products)
}
