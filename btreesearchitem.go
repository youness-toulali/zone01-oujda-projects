package piscine

func BTreeSearchItem(root *TreeNode, elem string) *TreeNode {
	if root == nil {
		return nil
	}
	CurrentNode := root
	ParentNode := CurrentNode
	for CurrentNode != nil {
		if CurrentNode.Data == elem {
			CurrentNode.Parent = ParentNode
			return CurrentNode
		} else if CurrentNode.Data > elem {
			ParentNode = CurrentNode
			CurrentNode = CurrentNode.Left
		} else {
			ParentNode = CurrentNode
			CurrentNode = CurrentNode.Right
		}
	}
	return nil
}
