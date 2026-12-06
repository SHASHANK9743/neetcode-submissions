/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func reverseList(head *ListNode) *ListNode {
	var prev_node *ListNode
	for head != nil {
		temp_node := head
		head = head.Next
		temp_node.Next = prev_node
		prev_node = temp_node
	}
	return prev_node
}
