package piscine

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return root
	} else if root.Data == elem {
		return root
	}
	CurrentNode := root
	for CurrentNode != nil {
		if CurrentNode.Data == elem {
			CurrentNode.Parent = root
			return CurrentNode
		}
		if CurrentNode.Data > elem {
			CurrentNode = CurrentNode.Left
		} else {
			CurrentNode = CurrentNode.Right
		}
	}
	return root
}
