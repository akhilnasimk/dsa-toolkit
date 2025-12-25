# DSA Basics Toolkit

A comprehensive **Data Structures & Algorithms (DSA) toolkit** implemented in **Go**. This toolkit provides modular, interface-based implementations of fundamental data structures along with tests. It is ideal for learning, practicing, or using in small projects.

---

## 📂 Folder Structure

DS/
├── Stack/
│ ├── ArrayStack.go
│ ├── LinkedListStack.go
│ └── Stack_interface.go
├── Queue/
│ ├── ArrayQueue.go
│ ├── LinkedListQueue.go
│ └── Queue_interface.go
├── Heap/
│ ├── MaxHeap.go
│ ├── MinHeap.go
│ └── Heap_interface.go
├── Tree/
│ ├── Bst_code.go
│ └── Bst_interface.go
├── hashMap/
│ ├── hashTable_code.go
│ └── hashTable_interface.go
Tests/
├── stack_test.go
├── queue_test.go
├── heap_test.go
├── bst_test.go
└── hashTable_test.go

markdown
Copy code

---

## 🛠 Features

### Stack
- Array-based stack
- Linked-list based stack
- Methods: `Push`, `Pop`, `Peek`, `IsEmpty`, `Size`
- Interface-based for easy swapping

### Queue
- Array-based queue
- Linked-list based queue
- Methods: `Enqueue`, `Dequeue`, `Peek`, `IsEmpty`, `Size`
- Interface-based design

### Heap
- MaxHeap
- MinHeap
- Methods: `Insert`, `Extract`
- Supports interface-based usage

### Binary Search Tree (BST)
- Node-based BST
- Methods: `Insert`, `Search`, `Delete`, `Inorder`, `Preorder`, `Postorder`
- Interface-based for generic usage
- Traversals return slices for toolkit usage

### Hash Table
- Fixed-size hash table with separate chaining (linked list)
- Methods: `Insert`, `Search`, `Delete`
- Prevents duplicates
- Demonstrates basic hashing mechanism

---

## ⚡ Installation

```bash
    git clone https://github.com/akhilnasimk/dsa-toolkit.git
    cd dsa-toolkit
    go mod tidy



🧪 Usage / Examples
Stack : 
    stack := stack.NewArrayStack()
    stack.Push(10)
    stack.Push(20)
    val, _ := stack.Pop()
    fmt.Println(val) // 20

Queue : 
    queue := queue.NewArrayQueue()
    queue.Enqueue(5)
    queue.Enqueue(10)
    val := queue.Dequeue()
    fmt.Println(val) // 5


Heap : 
    maxHeap := heap.NewMaxHeap()
    maxHeap.Insert(10)
    maxHeap.Insert(5)
    fmt.Println(maxHeap.Extract()) // 10


BST : 
    bst := tree.NewBST(10)
    bst.Insert(5)
    bst.Insert(15)
    fmt.Println(bst.Search(5)) // true
    fmt.Println(bst.Inorder()) // [5, 10, 15]

Hash Table : 
    ht := hashmap.Init()
    ht.Insert("Alice")
    ht.Insert("Bob")
    fmt.Println(ht.Search("Alice")) // true
    ht.Delete("Alice")


✅ Testing
All data structures have corresponding test files in the Tests folder. Run all tests with:

go test ./DS_Tests/...
go test ./Algo_Tests/...


💡 Notes: 
    All DS are interface-based, so implementations can be swapped easily.

    Generic operations return values in slices for easy processing.

    Constructors are provided for each DS to prevent nil-pointer issues.

    Currently supports int and string types. Future improvements can include Go generics.

