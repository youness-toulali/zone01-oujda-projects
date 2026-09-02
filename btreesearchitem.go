package piscine

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return nil
	}
	CurrentNode := root
	for CurrentNode != nil {
		if CurrentNode.Data == elem {
			CurrentNode.Parent = root
			return CurrentNode
		} else if CurrentNode.Data > elem {
			CurrentNode = CurrentNode.Left
		} else {
			CurrentNode = CurrentNode.Right
		}
	}
	return nil
}
