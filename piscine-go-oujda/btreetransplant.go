package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	node1 := BTreeTransplant(root.Left, node, rplc)
	node2 := BTreeTransplant(root.Right, node, rplc)
	if node1 != nil {
		if node1 == node {
			rplc.Parent = node1.Parent
			*node1 = *rplc
			return root
		}
	}
	if node2 != nil {
		if node2 == node {
			rplc.Parent = node2.Parent
			*node2 = *rplc
			return root
		}
	}
	return root
}
