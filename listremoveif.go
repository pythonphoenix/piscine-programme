package piscine

func ListRemoveIf(l *List, data_ref interface{}) {
	if l == nil {
		return
	}

	// remove from the head while matches
	for l.Head != nil && l.Head.Data == data_ref {
		l.Head = l.Head.Next
	}

	// if list becomes empty
	if l.Head == nil {
		l.Tail = nil
		return
	}

	prev := l.Head
	current := l.Head.Next

	for current != nil {
		if current.Data == data_ref {
			prev.Next = current.Next
			current = current.Next
		} else {
			prev = current
			current = current.Next
		}
	}

	// update tail
	l.Tail = prev
}
