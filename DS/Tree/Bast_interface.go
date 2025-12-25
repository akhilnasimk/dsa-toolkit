package tree

// BSTInterface defines the basic methods any BST implementation should have
type BSTInterface interface {
	Insert(int) bool
	Search(int) bool
	Delete(int) bool
	Inorder() []int
	Preorder() []int
	Postorder() []int
}
