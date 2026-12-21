package payments

import "testing"

func TestMoney(t *testing.T) {
	if got := Money(150).String(); got != "$1.50" {
		t.Errorf("positive String() = %q", got)
	}
	if got := Money(-75).String(); got != "$-0.75" {
		t.Errorf("negative String() = %q", got)
	}
	if got := Money(-1 << 63).String(); got != "$-92233720368547758.08" {
		t.Errorf("MinInt64 String() = %q", got)
	}
	if got := Money(50).Add(25); got != 75 {
		t.Errorf("Add() = %d, want 75", got)
	}
	if got := Money(100).Subtract(40); got != 60 {
		t.Errorf("Subtract() = %d, want 60", got)
	}
	if got := Money(50).Multiply(3); got != 150 {
		t.Errorf("Multiply() = %d, want 150", got)
	}
}

func TestCart(t *testing.T) {
	var cart Cart
	if err := cart.AddProduct("apple", 5); err != nil {
		t.Fatal(err)
	}
	if err := cart.AddProduct("apple", 2); err != nil {
		t.Fatal(err)
	}
	if cart.Items["apple"] != 7 {
		t.Fatalf("apple count = %d, want 7", cart.Items["apple"])
	}
	before := cart.Items["apple"]
	if err := cart.AddProduct("apple", 0); err == nil {
		t.Fatal("AddProduct(0) should return an error")
	}
	if cart.Items["apple"] != before {
		t.Fatal("cart changed after rejected quantity")
	}
	if err := cart.AddProduct("apple", -1); err == nil {
		t.Fatal("AddProduct(-1) should return an error")
	}

	products := map[ProductID]Product{
		"apple":  {ID: "apple", Price: 50},
		"banana": {ID: "banana", Price: 30},
	}
	if err := cart.AddProduct("banana", 3); err != nil {
		t.Fatal(err)
	}
	if err := cart.AddProduct("missing", 9); err != nil {
		t.Fatal(err)
	}
	if got := cart.TotalPrice(products); got != 440 {
		t.Errorf("TotalPrice() = %d cents, want 440", got)
	}
}

func TestTotalPriceIgnoresMissingProducts(t *testing.T) {
	cart := Cart{Items: map[ProductID]Count{"missing": 2}}
	if got := cart.TotalPrice(nil); got != 0 {
		t.Errorf("TotalPrice() = %v, want 0", got)
	}
}
