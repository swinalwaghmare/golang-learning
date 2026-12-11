package main

import "fmt"

type Counter struct {
	value int
	name string
}

func  NewCounter(name string) Counter {
	return Counter{
		value: 0,
		name: name,
	}
}

func (c *Counter) Increment() {
	c.value++
}

func (c *Counter) Decrement() {
	if c.value > 0 {
		c.value --
	}
}

func (c *Counter) Reset() {
	c.value = 0
}

func (c Counter) Value() int {
	return c.value
}

func (c Counter) String() string {
	return fmt.Sprintf("%s: %d", c.name, c.value)
}

func main() {
	visitors := NewCounter("Visitors")

	visitors.Increment()
	visitors.Increment()
	visitors.Increment()

	fmt.Println(visitors)
	fmt.Println("Current value:", visitors.Value())

	visitors.Decrement()
	fmt.Println(visitors)

	visitors.Reset()
	fmt.Println(visitors)
}