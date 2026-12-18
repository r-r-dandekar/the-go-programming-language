package main

import (
	"fmt"
	"log"
	"net/http"
	"strconv"
	"text/template"
)

func main() {
	db := database{"shoes": 50, "socks": 5}
	http.HandleFunc("/list", db.list)
	http.HandleFunc("/price", db.price)
	http.HandleFunc("/create", db.create)
	http.HandleFunc("/update", db.update)
	http.HandleFunc("/delete", db.delete)
	log.Fatal(http.ListenAndServe("localhost:8000", nil))
}

var listTemplate = template.Must(template.ParseFiles("templates/list.html"))

type database map[string]dollars

func (db database) list(w http.ResponseWriter, req *http.Request) {
	if err := listTemplate.Execute(w, db); err != nil {
		log.Fatal(err)
	}
	// for item, price := range db {
	// 	fmt.Fprintf(w, "%s: %s\n", item, price)
	// }
}
func (db database) price(w http.ResponseWriter, req *http.Request) {
	item := req.URL.Query().Get("item")
	price, ok := db[item]
	if !ok {
		w.WriteHeader(http.StatusNotFound) // 404
		fmt.Fprintf(w, "no such item: %q\n", item)
		return
	}
	fmt.Fprintf(w, "%s\n", price)
}
func (db database) create(w http.ResponseWriter, req *http.Request) {
	item := req.URL.Query().Get("item")
	price := req.URL.Query().Get("price")
	_, ok := db[item]
	if ok {
		w.WriteHeader(http.StatusConflict) // 409
		fmt.Fprintf(w, "item already exists: %q\n", item)
		return
	}
	priceFloat, err := strconv.ParseFloat(price, 64)
	if err != nil {
		w.WriteHeader(http.StatusConflict) // 409
		fmt.Fprintf(w, "setting price of %q: price must be a float: %q\n", item, price)
		return
	}
	db[item] = dollars(priceFloat)
	fmt.Fprintf(w, "Created - %s : %s\n", item, price)
}
func (db database) update(w http.ResponseWriter, req *http.Request) {
	item := req.URL.Query().Get("item")
	price := req.URL.Query().Get("price")
	_, ok := db[item]
	if !ok {
		w.WriteHeader(http.StatusConflict) // 404
		fmt.Fprintf(w, "no such item: %q\n", item)
		return
	}
	priceFloat, err := strconv.ParseFloat(price, 64)
	if err != nil {
		w.WriteHeader(http.StatusConflict) // 409
		fmt.Fprintf(w, "setting price of %q: price must be a float: %q\n", item, price)
		return
	}
	db[item] = dollars(priceFloat)
	fmt.Fprintf(w, "Updated - %s : %s\n", item, price)
}
func (db database) delete(w http.ResponseWriter, req *http.Request) {
	item := req.URL.Query().Get("item")
	_, ok := db[item]
	if !ok {
		w.WriteHeader(http.StatusNotFound) // 404
		fmt.Fprintf(w, "no such item: %q\n", item)
		return
	}
	delete(db, item)
	fmt.Fprintf(w, "Deleted %s\n", item)
}

type dollars float32

func (d dollars) String() string { return fmt.Sprintf("$%.2f", d) }
