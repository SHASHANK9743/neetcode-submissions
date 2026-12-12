/**
 * Definition for singly-linked list.
 * type ListNode struct {
 *     Val int
 *     Next *ListNode
 * }
 */
func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	result := &ListNode{}
	dummy := result
	carry := 0
	for l1 != nil && l2 != nil {
		temp_sum := l1.Val + l2.Val + carry
		if temp_sum > 9 {
			carry = 1
			result.Val = temp_sum % 10
		} else {
			carry = 0
			result.Val = temp_sum
		}
		if l1.Next != nil || l2.Next != nil {
			result.Next = &ListNode{}
			result = result.Next
		}
		l1 = l1.Next
		l2 = l2.Next
	}
	if l1 != nil {
		for l1 != nil {
			temp_sum := l1.Val + carry
			if temp_sum > 9 {
				carry = 1
				result.Val = temp_sum % 10
			} else {
				carry = 0
				result.Val = temp_sum
			}
			if l1.Next != nil {
				result.Next = &ListNode{}
				result = result.Next
			}
			l1 = l1.Next
		}
	} else if l2 != nil {
		temp_sum := l2.Val + carry
		if temp_sum > 9 {
			carry = 1
			result.Val = temp_sum % 10
		} else {
			carry = 0
			result.Val = temp_sum
		}
		if l2.Next != nil {
			result.Next = &ListNode{}
			result = result.Next
		}
		l2 = l2.Next
	}
	if carry > 0 {
		result.Next = &ListNode{Val: 1}
	}
	return dummy
}
