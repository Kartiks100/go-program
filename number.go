package main

type Number struct {
	a, b int
}

func add(r Number) {
	fmt.printf("add function result:%d\n", (r.a + r.b))
}
func (r Number) add() {
	fmt.printf("add method result:%d\n", (r.a + r.b))
}
func main() {
	r := Number{a: 100, b: 20}
	add(r)
	r.add()
	p := &r
	//add(p)

	p.add()

}
