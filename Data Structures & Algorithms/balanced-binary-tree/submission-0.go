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

func isBalanced(root *TreeNode) bool {
	if root == nil {
		return true
	}
	queue := []*TreeNode{root}
	for len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]
		left_height := 0
		right_height := 0
		if curr.Left != nil {
			left_height = maxDepth(curr.Left)
			queue = append(queue, curr.Left)
		}
		if curr.Right != nil {
			right_height = maxDepth(curr.Right)
			queue = append(queue, curr.Right)
		}
		if left_height > right_height {
			if (left_height - right_height) > 1 {
				return false
			}
		} else {
			if (right_height - left_height) > 1 {
				return false
			}
		}
	}
	return true
}
