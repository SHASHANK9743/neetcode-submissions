/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func levelOrder(root *TreeNode) [][]int {
	type TreeNodeWithHeight struct {
		Node   *TreeNode
		Height int
	}
	queue := []*TreeNodeWithHeight{{Node: root, Height: 0}}
	result_h := []*TreeNodeWithHeight{}
	for len(queue) != 0 {
		current := queue[0]
		queue = queue[1:]
		if current.Node != nil {
			result_h = append(result_h, current)
			queue = append(queue, &TreeNodeWithHeight{Node: current.Node.Left, Height: current.Height + 1})
			queue = append(queue, &TreeNodeWithHeight{Node: current.Node.Right, Height: current.Height + 1})
		}
	}
	result := [][]int{}
	for _, v := range result_h {
		if len(result)-1 < v.Height {
			result = append(result, []int{v.Node.Val})
		} else {
			result[v.Height] = append(result[v.Height], v.Node.Val)
		}
	}
	return result
}
