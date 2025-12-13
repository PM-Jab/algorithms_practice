package main

import (
	"encoding/csv"
	"fmt"
	"log"
	"os"
	"strconv"
	"time"
)

type Product struct {
	ProductID int
	Name      string
	Quantity  int
	Price     float64
}

func random(min, max int) int {
	return int(time.Now().UnixMicro()%int64(max-min) + int64(min))
}

func generateProductWarehouse(totalProducts int) {
	if totalProducts > 9999 {
		fmt.Println("totalProducts cannot exceed 9999, setting to 9999")
		totalProducts = 9999
	}
	f, err := os.Create("product_warehouse.csv")
	if err != nil {
		fmt.Println("failed to create product_warehouse.csv:", err)
		return
	}
	defer f.Close()

	w := csv.NewWriter(f)
	defer w.Flush()
	if err := w.Write([]string{"ProductID", "Name", "Quantity", "Price"}); err != nil {
		fmt.Println("failed to write header:", err)
		return
	}

	// product := make([]Product, totalProducts)

	productID := 0
	categories := []string{"Electronics", "Clothing", "Books", "Home", "Toys"}
	name := ""
	quantity := 0
	price := 0.0
	exist := 0
	for i := 1; exist <= totalProducts; i++ {
		if random(0, 2) == 0 {
			productID = i
			exist++
		} else {
			continue
		}
		name = fmt.Sprintf("%s_Item_X%06dI%05d", categories[random(0, len(categories))], i, random(1, 99999))
		quantity = random(1, 100)
		price = float64(random(100, 10000)) / 100.0

		record := []string{
			fmt.Sprintf("%d", productID),
			name,
			fmt.Sprintf("%d", quantity),
			fmt.Sprintf("%.2f", price),
		}
		if err := w.Write(record); err != nil {
			fmt.Println("failed to write record:", err)
			return
		}
	}
}

func binarySearchProduct(products []Product, targetID int) *Product {
	low, high := 0, len(products)-1

	for low < high {
		mid := low + (high-low)/2
		if products[mid].ProductID == targetID {
			return &products[mid]
		} else if products[mid].ProductID < targetID {
			low = mid + 1
		} else {
			high = mid - 1
		}
	}

	return nil
}

func readProductWarehouse() []Product {
	f, err := os.Open("product_warehouse.csv")
	if err != nil {
		log.Fatalf("%s", err)
	}
	r := csv.NewReader(f)

	records, err := r.ReadAll()
	if err != nil {
		log.Fatalf("%s", err)
	}

	var products []Product
	for _, record := range records[1:] {
		productID, err := strconv.Atoi(record[0])
		if err != nil {
			log.Fatalf("Failed to convert productID to int error: %s", err)
		}
		name := record[1]
		quantity, err := strconv.Atoi(record[2])
		if err != nil {
			log.Fatalf("Failed to convert quantity to int error: %s", err)
		}
		price, err := strconv.ParseFloat(record[3], 64)
		if err != nil {
			log.Fatalf("Failed to convert price to int error: %s", err)
		}

		products = append(products, Product{productID, name, quantity, price})
	}

	return products
}

func main() {
	// generateProductWarehouse(10000)
	products := readProductWarehouse()

	// find specific productID if its exists and print its details
	targetProduct := binarySearchProduct(products, 517)

	if targetProduct != nil {
		fmt.Println("Product is existed")
		fmt.Printf("ProductID: %d, Name: %s, Quantity: %d, Price: %f", targetProduct.ProductID, targetProduct.Name, targetProduct.Quantity, targetProduct.Price)
	} else {
		fmt.Println("Sorry product is not exist")
	}
}
