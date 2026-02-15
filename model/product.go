package model

type Product struct {
	ID         int    `json:"id"`
	NamaProduk string `json:"namaProduk"`
	Kategori   string `json:"kategori"`
	Harga      int    `json:"harga"`
}
