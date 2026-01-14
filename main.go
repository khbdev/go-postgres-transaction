package main

import (
	"database/sql"

	"fmt"
	"log"

	_ "github.com/lib/pq"
)



type Order struct {
	ID       int
	UserID   int
	Product  string
	Quantity int
}

type Payment struct {
	ID      int
	OrderID int
	Amount  float64
}


func main(){
   	connStr := "host=localhost port=5432 user=postgres password=khasanov dbname=transactions sslmode=disable"
	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()


	tx, err := db.Begin()
if err != nil {
		log.Fatal(err)
	}

	var OrderID int
	order := Order{
		UserID: 1,
		Product: "Macbook",
		Quantity: 1,
	}

	err = tx.QueryRow(
		"INSERT INTO orders(user_id, product, quantity) VALUES ($1, $2, $3) RETURNING id",
		 order.UserID, order.Product, order.Quantity,
	).Scan(&OrderID)
if err != nil {
	tx.Rollback()
	log.Fatalf("Order qo'shishda xato: %v", err)
}

payment := Payment{
	OrderID: OrderID,
	Amount: 2000.0,
}
_, err = tx.Exec(
	"INSERT INTO  payments(order_id, amount) VALUES ($1, $2)", payment.OrderID, payment.Amount, 
)
if err != nil {
	tx.Rollback()
	log.Fatalf("Payment qo'shishda xato: %v", err)
}
err = tx.Commit()
if err != nil {
	log.Fatal(err)
}
fmt.Println("Order va payment Succuess")

rows, err := db.Query("SELECT id, user_id, product, quantity FROM orders")
if err != nil {
	log.Fatal(err)
}
defer rows.Close()

for rows.Next() {
	var o Order
	err := rows.Scan(&o.ID, &o.UserID, &o.Product, &o.Quantity)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(o)
}

if err := rows.Err(); err != nil {
	log.Fatal(err)
}


}


