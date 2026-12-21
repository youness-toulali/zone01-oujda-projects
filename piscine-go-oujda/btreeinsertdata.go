package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	newNode := &TreeNode{Data: data}
	if root == nil {
		root = newNode
		return root
	}
	LastNode := root.Left
	PrevNode := root
	newNode.Parent = PrevNode
	if root.Data > newNode.Data {
		if root.Left == nil {
			root.Left = newNode
			return root
		}
	} else {
		if root.Right == nil {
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
