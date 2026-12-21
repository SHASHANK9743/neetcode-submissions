/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func isSameTree(p *TreeNode, q *TreeNode) bool {
	if p == nil && q == nil {
		return true
	}

	if p == nil && q != nil {
		return false
	}

	if p != nil && q == nil {
		return false
	}
	p_queue := []*TreeNode{q}
	q_queue := []*TreeNode{p}

	for len(p_queue) != 0 && len(q_queue) != 0 {
		p_curr := p_queue[0]
		p_queue = p_queue[1:]
		q_curr := q_queue[0]
		q_queue = q_queue[1:]
		if p_curr.Val != q_curr.Val {
			return false
		} else {
			if p_curr.Left != nil && q_curr.Left == nil {
				return false
			} else if p_curr.Left == nil && q_curr.Left != nil {
				return false
			} else if p_curr.Right != nil && q_curr.Right == nil {
				return false
			} else if p_curr.Right == nil && q_curr.Right != nil {
				return false
			}
			if p_curr.Left != nil {
				p_queue = append(p_queue, p_curr.Left)
			}
			if q_curr.Left != nil {
				q_queue = append(q_queue, q_curr.Left)
			}
			if p_curr.Right != nil {
				p_queue = append(p_queue, p_curr.Right)
			}
			if q_curr.Right != nil {
				q_queue = append(q_queue, q_curr.Right)
			}
		}
	}
	if len(p_queue) > 0 || len(q_queue) > 0 {
		return false
	}
	return true
}

func isSubtree(root *TreeNode, subRoot *TreeNode) bool {
	root_queue := []*TreeNode{root}
	for len(root_queue) != 0 {
		current := root_queue[0]
		root_queue = root_queue[1:]
		if current != nil {
			if current.Val == subRoot.Val {
				if isSameTree(current, subRoot) {
					return true
				}
			}
			root_queue = append(root_queue, current.Left)
			root_queue = append(root_queue, current.Right)
		}
	}
	return false
}
