package hashtable

type HashTable interface {
	Insert(key string) error
	Search(key string) bool
	Delete(key string) error
}
