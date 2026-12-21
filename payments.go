package payments

import (
	"errors"
	"fmt"
)

// Money stores a monetary amount in cents.
type Money int64

// Count stores a quantity of products.
type Count int64

// ProductID identifies a product.
type ProductID string

// String formats money as dollars and cents, placing a negative sign after $.
func (m Money) String() string {
	negative := m < 0
	cents := uint64(m)
	if negative {
		cents = uint64(-(int64(m) + 1)) + 1
	}
	sign := ""
	if negative {
		sign = "-"
	}
	return fmt.Sprintf("$%s%d.%02d", sign, cents/100, cents%100)
}

// Add returns the sum of m and other.
func (m Money) Add(other Money) Money {
	return m + other
}

// Subtract returns m minus other.
func (m Money) Subtract(other Money) Money {
	return m - other
}

// Multiply returns m scaled by count.
func (m Money) Multiply(count Count) Money {
	return Money(int64(m) * int64(count))
}

// Product describes an item in the product catalog.
type Product struct {
	ID        ProductID
	Name      string
	Price     Money
	Available Count
}

// Cart holds product quantities keyed by product ID.
type Cart struct {
	Items map[ProductID]Count
}

// AddProduct adds a positive quantity to the cart.
func (c *Cart) AddProduct(id ProductID, count Count) error {
	if count <= 0 {
		return errors.New("product count must be positive")
	}
	if c.Items == nil {
		c.Items = make(map[ProductID]Count)
	}
	c.Items[id] += count
	return nil
}

// TotalPrice returns the sum of known cart items using catalog prices.
func (c Cart) TotalPrice(products map[ProductID]Product) Money {
	var total Money
	for id, count := range c.Items {
		product, found := products[id]
		if !found {
			continue
		}
		total = total.Add(product.Price.Multiply(count))
	}
	return total
}
