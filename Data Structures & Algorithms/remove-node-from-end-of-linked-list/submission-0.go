/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func removeNthFromEnd(head *ListNode, n int) *ListNode {
	if head.Next == nil && n == 1 {
		return nil
	}
	dummy := head
	front := head
	length := 0
	for head != nil {
		length = length + 1
		head = head.Next
	}
	if length == n {
		dummy = dummy.Next
		return dummy
	}
	position := length - n + 1
	idx := 1
	for front.Next != nil {
		if idx >= position-1 {
			break
		} else {
			front = front.Next
			idx = idx + 1
		}
	}
	front.Next = front.Next.Next
	return dummy
}