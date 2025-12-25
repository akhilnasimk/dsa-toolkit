package tree

// ------------------
// TreeNode struct
type TreeNode struct {
	Val   int
	Left  *TreeNode
	Right *TreeNode
}

// ------------------
// Constructor
func NewBST(rootVal int) BSTInterface {
	return &TreeNode{Val: rootVal}
}

// ------------------
// Insertion
func (n *TreeNode) Insert(val int) bool {
	if n == nil {
		return false
	}

	if val < n.Val {
		if n.Left == nil {
			n.Left = &TreeNode{Val: val}
			return true
		}
		return n.Left.Insert(val)
	} else if val > n.Val {
		if n.Right == nil {
			n.Right = &TreeNode{Val: val}
			return true
		}
		return n.Right.Insert(val)
	}
	// duplicate value
	return false
}

// ------------------
// Search
func (n *TreeNode) Search(val int) bool {
	if n == nil {
		return false
	}
	if val == n.Val {
		return true
	}
	if val < n.Val {
		return n.Left.Search(val)
	}
	return n.Right.Search(val)
}

// ------------------
// Delete (returns bool for BSTInterface)
func (n *TreeNode) Delete(val int) bool {
	if n == nil {
		return false
	}

	newRoot := n.deleteHelper(val)
	if newRoot != nil {
		*n = *newRoot
		return true
	}
	return false
}

// deleteHelper returns the new root after deletion
func (n *TreeNode) deleteHelper(val int) *TreeNode {
	if n == nil {
		return nil
	}

	if val < n.Val {
		n.Left = n.Left.deleteHelper(val)
	} else if val > n.Val {
		n.Right = n.Right.deleteHelper(val)
	} else {
		// Node to delete found
		if n.Left == nil {
			return n.Right
		} else if n.Right == nil {
			return n.Left
		}

		// Node has two children: replace with min in right subtree
		min := n.Right.Min()
		n.Val = min
		n.Right = n.Right.deleteHelper(min)
	}
	return n
}

// ------------------
// Min helper
func (n *TreeNode) Min() int {
	if n.Left == nil {
		return n.Val
	}
	return n.Left.Min()
}

// ------------------
// Traversals (return slice)
func (n *TreeNode) Inorder() []int {
	if n == nil {
		return []int{}
	}
	res := n.Left.Inorder()
	res = append(res, n.Val)
	res = append(res, n.Right.Inorder()...)
	return res
}

func (n *TreeNode) Preorder() []int {
	if n == nil {
		return []int{}
	}
	res := []int{n.Val}
	res = append(res, n.Left.Preorder()...)
	res = append(res, n.Right.Preorder()...)
	return res
}

func (n *TreeNode) Postorder() []int {
	if n == nil {
		return []int{}
	}
	res := n.Left.Postorder()
	res = append(res, n.Right.Postorder()...)
	res = append(res, n.Val)
	return res
}
