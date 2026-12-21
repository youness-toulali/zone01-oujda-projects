package piscine

func BTreeApplyByLevel(root *TreeNode, f func(...interface{}) (int, error)) {
	if root == nil {
		return
	}
	slc := []*TreeNode{root}
	LvlLen := 1
	for len(slc) > 0 {
		LvlLen = len(slc)
		for i := 0; i < LvlLen; i++ {
			CurrentNode := slc[0]
			slc = slc[1:]
			f(CurrentNode.Data)
			if CurrentNode.Left != nil {
				slc = append(slc, CurrentNode.Left)
			}
			if CurrentNode.Right != nil {
				slc = append(slc, CurrentNode.Right)
			}
		}
	}
}
