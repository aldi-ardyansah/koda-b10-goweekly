package goweekly3

import "fmt"

type Item struct {
	ID    string
	Name  string
	Stock int
}

type InventoryManager struct {
	Items map[string]*Item
}

func NewInventoryManager() *InventoryManager {
	return &InventoryManager{
		Items: make(map[string]*Item),
	}
}

func (im *InventoryManager) AddItem(item *Item) error {
	if _, exists := im.Items[item.ID]; exists {
		return fmt.Errorf("barang dengan ID %s sudah terdaftar", item.ID)
	}

	im.Items[item.ID] = item

	return nil
}

func (im *InventoryManager) GetItem(id string) (*Item, error) {
	item, exists := im.Items[id]

	if !exists {
		return nil, fmt.Errorf("barang dengan ID %s tidak ditemukan", id)
	}

	return item, nil
}
