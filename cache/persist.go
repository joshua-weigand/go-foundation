package cache

import (
	"encoding/gob"
	"os"
)

func (c *Cache[T]) SaveToFile(path string) error {
	c.mu.RLock()
	defer c.mu.RUnlock()

	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	enc := gob.NewEncoder(file)
	return enc.Encode(c.items)
}

func (c *Cache[T]) LoadFromFile(path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	dec := gob.NewDecoder(file)
	items := make(map[string]item[T])
	if err := dec.Decode(&items); err != nil {
		return err
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = items
	return nil
}
