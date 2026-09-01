package piscine

type TreeNode struct {
	Left, Right, Parent *TreeNode
	Data                string
}

func BTreeInsertData(root *TreeNode, data string) *TreeNode {
	newNode := &TreeNode{Data: data}
	if root.Data > newNode.Data {
		if root.Left == nil {
			root.Left = newNode
			return root
		}
		if root.Left.Data > newNode.Data {
			root.Left.Left = newNode
		} else {
			root.Left.Right = newNode
		}
	} else {
		if root.Right == nil {
			root.Right = newNode
			return root
		}
		if root.Right.Data > newNode.Data {
			root.Right.Left = newNode
		} else {
			root.Right.Right = newNode
		}
	}
	return root
}
