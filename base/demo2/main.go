package main

type IClothes interface {
	setName(name string)
	setSize(size int)
	GetName() string
	GetSize() int
}

type Clothes struct {
	name string
	size int
}

func (c *Clothes) setName(name string) {
	c.name = name
}
func (c *Clothes) setSize(size int) {
	c.size = size
}
func (c *Clothes) GetName() string {
	return c.name
}
func (c *Clothes) GetSize() int {
	return c.size
}

func main() {
}
