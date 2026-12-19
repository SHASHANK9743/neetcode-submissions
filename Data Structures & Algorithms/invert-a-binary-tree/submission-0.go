/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func invertTree(root *TreeNode) *TreeNode {
	queue := []*TreeNode{root}
	for len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr != nil {
			queue = append(queue, curr.Left)
			queue = append(queue, curr.Right)
			temp := curr.Left
			curr.Left = curr.Right
			curr.Right = temp
		}
	}
	return root
}
