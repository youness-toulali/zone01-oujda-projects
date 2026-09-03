package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	newNode := &TreeNode{Data: data}

	LastNode := root.Left
	PrevNode := root

	if root.Data > newNode.Data {
		if root.Left == nil {
			newNode.Parent = PrevNode
			root.Left = newNode
			return root
		}
	} else {
		if root.Right == nil {
			newNode.Parent = PrevNode
			root.Right = newNode
			return root
		}
		LastNode = root.Right
	}

	for LastNode != nil {
		PrevNode = LastNode
		if LastNode.Data > newNode.Data {
			LastNode = LastNode.Left
		} else {
			LastNode = LastNode.Right
		}
	}
	newNode.Parent = PrevNode
	if PrevNode.Data > newNode.Data {
		PrevNode.Left = newNode
	} else {
		PrevNode.Right = newNode
	}
	return root
}
