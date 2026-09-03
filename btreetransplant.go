package piscine

func BTreeTransplant(root, node, rplc *TreeNode) *TreeNode {
	if root == nil {
		return nil
	}
	node1 := BTreeTransplant(root.Left, node, rplc)
	node2 := BTreeTransplant(root.Right, node, rplc)
	if node1 == node {
		node1.Data = rplc.Data
		return root
	} else if node2 == node {
		node2.Data = rplc.Data
		return root
	}
	return root
}
