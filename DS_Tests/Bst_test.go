package Test

import (
	"reflect"
	"testing"

	tree "github.com/akhilnasimk/dsa-toolkit/DS/Tree"
)

func testBSTBehavior(t *testing.T, bst tree.BSTInterface) {
    // Root already exists, skip 10
    if !bst.Insert(5) {
        t.Fatalf("failed to insert 5")
    }
    if !bst.Insert(15) {
        t.Fatalf("failed to insert 15")
    }
    if !bst.Insert(12) {
        t.Fatalf("failed to insert 12")
    }

    // Search nodes
    if !bst.Search(10) {
        t.Fatalf("10 should exist")
    }
    if bst.Search(7) {
        t.Fatalf("7 should not exist")
    }

    // Traversals
    inorder := bst.Inorder()
    expectedInorder := []int{5, 10, 12, 15}
    if !reflect.DeepEqual(inorder, expectedInorder) {
        t.Fatalf("inorder traversal mismatch, got %v, expected %v", inorder, expectedInorder)
    }

    preorder := bst.Preorder()
    expectedPreorder := []int{10, 5, 15, 12}
    if !reflect.DeepEqual(preorder, expectedPreorder) {
        t.Fatalf("preorder traversal mismatch, got %v, expected %v", preorder, expectedPreorder)
    }

    postorder := bst.Postorder()
    expectedPostorder := []int{5, 12, 15, 10}
    if !reflect.DeepEqual(postorder, expectedPostorder) {
        t.Fatalf("postorder traversal mismatch, got %v, expected %v", postorder, expectedPostorder)
    }

    // Delete leaf
    if !bst.Delete(12) {
        t.Fatalf("failed to delete 12")
    }
    if bst.Search(12) {
        t.Fatalf("12 should no longer exist")
    }

    // Delete node with one child
    if !bst.Delete(15) {
        t.Fatalf("failed to delete 15")
    }
    if bst.Search(15) {
        t.Fatalf("15 should no longer exist")
    }

    // Delete root node
    if !bst.Delete(10) {
        t.Fatalf("failed to delete 10")
    }
    if bst.Search(10) {
        t.Fatalf("10 should no longer exist")
    }

    // Remaining nodes
    inorderAfter := bst.Inorder()
    expectedAfter := []int{5}
    if !reflect.DeepEqual(inorderAfter, expectedAfter) {
        t.Fatalf("final inorder mismatch, got %v, expected %v", inorderAfter, expectedAfter)
    }
}


// Test TreeNode BST
func TestTreeNodeBST(t *testing.T) {
	root := tree.NewBST(10)
	testBSTBehavior(t, root)
}
