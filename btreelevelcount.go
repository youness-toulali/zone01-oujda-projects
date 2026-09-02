package piscine

func BTreeLevelCount(root *TreeNode) int {
	if root == nil {
		return 0
	}
	RightNodes := 1 + BTreeLevelCount(root.Right)
	LeftNodes := 1 + BTreeLevelCount(root.Left)
	if RightNodes > LeftNodes {
		return RightNodes
	}
	return LeftNodes
}
