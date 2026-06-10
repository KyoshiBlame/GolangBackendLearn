package main

import (
	"log"
)

type Data struct {
	ID string
}

type DataReader interface {
	Retriver(ID string) (*Data, error)
}

type Cache struct {
	m  map[string]*Data
	dr DataReader
}

func NewCache(dr DataReader) *Cache {
	return &Cache{
		m:  make(map[string]*Data),
		dr: dr,
	}
}

func (c *Cache) Get(ID string) (Data, bool) {
	data, exit := c.m[ID]

	if exit {
		return *data, true
	}

	data, err := c.dr.Retriver(ID)
	if err != nil {
		log.Printf("c.dr.Retrieve(ID): %s\n", err)
		return Data{}, false
	}

	c.m[data.ID] = data
	return *data, true
}

func main() {

}
