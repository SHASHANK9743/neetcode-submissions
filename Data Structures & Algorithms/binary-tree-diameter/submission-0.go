/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func maxDepth(root *TreeNode) int {
	if root == nil {
		return 0
	} else {
		return 1 + max(maxDepth(root.Left), maxDepth(root.Right))
	}
}

func diameterOfBinaryTree(root *TreeNode) int {
	queue := []*TreeNode{root}
	max_dia := -1
	for len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]
		curr_dia := 0
		if curr.Left != nil {
			curr_dia = curr_dia + maxDepth(curr.Left)
			queue = append(queue, curr.Left)
		}
		if curr.Right != nil {
			curr_dia = curr_dia + maxDepth(curr.Right)
			queue = append(queue, curr.Right)
		}
		if curr_dia > max_dia {
			max_dia = curr_dia
		}
	}
	return max_dia
}
