package piscine

func BTreeMin(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	node1 := BTreeMin(root.Right)
	node2 := BTreeMin(root.Left)
	if node1 != nil && node2 != nil {
		if node1.Data < node2.Data {
			return node1
		} else {
			return node2
		}
	}
	return root
}
