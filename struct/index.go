package main

import "fmt"

func main() {
	p1 := Product{1, "iPhone17", 100.55, Category{"Apple"}}
	p2 := Product{2, "S81", 100.55, Category{"Nokia"}}

	var p3 Product
	p3.Name = "Airpods"
	p3.Price = 50.99

	fmt.Println(p1, p2, p3)

	p4 := &Product{ID: 4, Name: "iPad", Price: 60.55}
	fmt.Printf("ID: %d, Name: %s, Price: %2.f", p4.ID, p4.Name, p4.Price)
	fmt.Println()
	p4.Display()

	p5 := &Product{Name: "PS5", Price: 100}
	p5.Discount(0.05)
	fmt.Println(p5)

}

type Product struct {
	ID    int
	Name  string
	Price float64
	Category
}

type Category struct {
	Name string
}

func (p Product) Display() {
	fmt.Printf("Product Details: %s - $ %.2f\n", p.Name, p.Price)
}
func (p *Product) Discount(rate float64) {
	p.Price = p.Price * (1 - rate)
}
