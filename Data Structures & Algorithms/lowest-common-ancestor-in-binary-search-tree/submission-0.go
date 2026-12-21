/**
 * Definition for a binary tree node.
 * type TreeNode struct {
 *     Val int
 *     Left *TreeNode
 *     Right *TreeNode
 * }
 */

func lowestCommonAncestor(root *TreeNode, p *TreeNode, q *TreeNode) *TreeNode {
	queue := []*TreeNode{root}
	for len(queue) != 0 {
		curr := queue[0]
		queue = queue[1:]
		if curr.Val == p.Val {
			return p
		}
		if curr.Val == q.Val {
			return q
		}
		if p.Val > q.Val && curr.Val > q.Val && curr.Val < p.Val {
			return curr
		}
		if p.Val < q.Val && curr.Val > p.Val && curr.Val < q.Val {
			return curr
		}
		if p.Val < curr.Val && q.Val < curr.Val {
			queue = append(queue, curr.Left)
		}
		if p.Val > curr.Val && q.Val > curr.Val {
			queue = append(queue, curr.Right)
		}
	}
	return root
}