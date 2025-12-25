package Test

import (
	"testing"

	hashtable "github.com/akhilnasimk/dsa-toolkit/DS/hashmap"
)

// Shared behavior test for any HashTable implementation
func testHashTableBehavior(t *testing.T, ht hashtable.HashTable) {
	// Insert new keys
	if err := ht.Insert("Alice"); err != nil {
		t.Fatalf("unexpected error inserting Alice: %v", err)
	}
	if err := ht.Insert("Bob"); err != nil {
		t.Fatalf("unexpected error inserting Bob: %v", err)
	}
	if err := ht.Insert("Charlie"); err != nil {
		t.Fatalf("unexpected error inserting Charlie: %v", err)
	}

	// Search keys
	if !ht.Search("Alice") {
		t.Fatalf("expected Alice to exist")
	}
	if !ht.Search("Bob") {
		t.Fatalf("expected Bob to exist")
	}
	if ht.Search("David") {
		t.Fatalf("David should not exist yet")
	}

	// Duplicate insertion should fail
	if err := ht.Insert("Alice"); err == nil {
		t.Fatalf("expected error inserting duplicate Alice")
	}

	// Delete existing key
	if err := ht.Delete("Bob"); err != nil {
		t.Fatalf("unexpected error deleting Bob: %v", err)
	}
	if ht.Search("Bob") {
		t.Fatalf("Bob should no longer exist")
	}

	// Delete non-existing key
	if err := ht.Delete("David"); err == nil {
		t.Fatalf("expected error deleting non-existing David")
	}

	// Delete remaining keys
	if err := ht.Delete("Alice"); err != nil {
		t.Fatalf("unexpected error deleting Alice: %v", err)
	}
	if err := ht.Delete("Charlie"); err != nil {
		t.Fatalf("unexpected error deleting Charlie: %v", err)
	}

	// HashTable should be empty now
	if ht.Search("Alice") || ht.Search("Charlie") {
		t.Fatalf("HashTable should be empty")
	}
}

// Test ChainedHashTable
func TestChainedHashTable(t *testing.T) {
	ht := hashtable.NewChainedHashTable()
	testHashTableBehavior(t, ht)
}
