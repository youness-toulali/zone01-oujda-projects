package piscine

func BTreeIsBinary(root *TreeNode) bool {
	if root == nil {
		return true
	}
	RightNode := BTreeIsBinary(root.Right)
	node := root.Right
	node2 := root.Left
	if node != nil && node2 != nil {
		if node.Data < node2.Data {
			return false
		}
	}
	LeftNode := BTreeIsBinary(root.Left)
	node = root.Right
	node2 = root.Left
	if node != nil && node2 != nil {
		if node.Data < node2.Data {
			return false
		}
	}
	return RightNode && LeftNode
}
