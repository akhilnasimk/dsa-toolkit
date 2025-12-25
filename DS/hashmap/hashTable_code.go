package hashtable

import "fmt"

const HashSize = 10

// Interface-compliant struct
type ChainedHashTable struct {
	Buckets [HashSize]*Bucket
}

// Constructor
func NewChainedHashTable() *ChainedHashTable {
	ht := &ChainedHashTable{}
	for i := range ht.Buckets {
		ht.Buckets[i] = &Bucket{}
	}
	return ht
}

// Interface methods
func (ht *ChainedHashTable) Insert(key string) error {
	index := hashString(key)
	return ht.Buckets[index].Insert(key)
}

func (ht *ChainedHashTable) Search(key string) bool {
	index := hashString(key)
	return ht.Buckets[index].Search(key)
}

func (ht *ChainedHashTable) Delete(key string) error {
	index := hashString(key)
	return ht.Buckets[index].Delete(key)
}

// -------------------
// Bucket linked list
type Bucket struct {
	head *BucketItem
}

type BucketItem struct {
	Key  string
	Next *BucketItem
}

func (b *Bucket) Insert(key string) error {
	if b.Search(key) {
		return fmt.Errorf("key already exists in bucket")
	}
	item := &BucketItem{Key: key, Next: b.head}
	b.head = item
	return nil
}

func (b *Bucket) Search(key string) bool {
	cur := b.head
	for cur != nil {
		if cur.Key == key {
			return true
		}
		cur = cur.Next
	}
	return false
}

func (b *Bucket) Delete(key string) error {
	if b.head == nil {
		return fmt.Errorf("bucket is empty")
	}
	if b.head.Key == key {
		b.head = b.head.Next
		return nil
	}
	cur := b.head
	for cur.Next != nil {
		if cur.Next.Key == key {
			cur.Next = cur.Next.Next
			return nil
		}
		cur = cur.Next
	}
	return fmt.Errorf("key not found")
}

// -------------------
// simple hash function
func hashString(s string) int {
	sum := 0
	for _, c := range s {
		sum += int(c)
	}
	return sum % HashSize
}
