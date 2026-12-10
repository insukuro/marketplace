package model

type Item struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Qty   int32  `json:"qty"`
	Price int64  `json:"price"`
}
