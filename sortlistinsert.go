package piscine

func SortListInsert(l *NodeI, data_ref int) *NodeI {
	newNode := &NodeI{Data: data_ref}

	// insert at beginning or empty list
	if l == nil || data_ref <= l.Data {
		newNode.Next = l
		return newNode
	}

	current := l

	// find position to insert
	for current.Next != nil && current.Next.Data < data_ref {
		current = current.Next
	}

	// insert in middle/end
	newNode.Next = current.Next
	current.Next = newNode

	return l
}
