package piscine

func BTreeMin(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	node2 := BTreeMin(root.Left)
	if node2 != nil {
		return node2
	}
	return root
}
