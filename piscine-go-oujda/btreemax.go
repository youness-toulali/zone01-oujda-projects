package piscine

func BTreeMax(root *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	node1 := BTreeMax(root.Left)
	node2 := BTreeMax(root.Right)
	if node1 != nil && node2 != nil {
		if node1.Data > node2.Data {
			return node1
		} else {
			return node2
		}
	}
	return root
}
