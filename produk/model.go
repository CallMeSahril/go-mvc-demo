package produk

type Produk struct {
	ID    uint    `json:"id" gorm:"primaryKey"`
	Nama  string  `json:"nama"`
	Harga float64 `json:"harga"`
	Stok  int     `json:"stok"`
}
