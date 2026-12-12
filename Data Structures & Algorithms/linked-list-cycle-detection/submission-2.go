/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */

func hasCycle(head *ListNode) bool {
	exists := make(map[*ListNode]bool)
	for head != nil {
		_, ok := exists[head]
		if ok {
			return true
		} else {
			exists[head] = true
			head = head.Next
		}
	}
	return false
}
