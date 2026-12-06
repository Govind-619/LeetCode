package main

import (
	"cmp"
	"math/rand"
)

const mod int64 = 1_000_000_007

func getFinalState(nums []int, k, mul int) []int {
	n := len(nums)

	if n == 0 {
		return nums
	}

	if k == 0 || mul == 1 {
		for i := range nums {
			nums[i] %= int(mod)
		}

		return nums
	}

	nodes := make([]treapNode, n)

	var t treap
	var maxNum int64

	for i, num := range nums {
		val := int64(num)

		if val > maxNum {
			maxNum = val
		}

		nums[i] %= int(mod)

		node := &nodes[i]
		node.item = elem{val: val, pos: i}
		node.priority = rand.Uint64()

		t.Insert(node)
	}

	multip := int64(mul)

	for ; k > 0; k-- {
		minimum := t.Min()
		if minimum == nil {
			break
		}

		if minimum.item.val*multip > maxNum {
			break
		}

		t.Delete(minimum)

		minimum.item.val *= multip
		t.Insert(minimum)
	}

	basePow := powMod(multip, k/n)
	extraPow := basePow * multip % mod

	extra := k % n
	for i := range n {
		node := t.ExtractMin()
		if node == nil {
			break
		}

		power := basePow
		if i < extra {
			power = extraPow
		}

		nums[node.item.pos] = int(node.item.val % mod * power % mod)
	}

	return nums
}

func powMod(base int64, exp int) int64 {
	res := int64(1)
	base %= mod

	for exp > 0 {
		if exp&1 == 1 {
			res = res * base % mod
		}

		base = base * base % mod
		exp >>= 1
	}

	return res
}

type elem struct {
	val int64
	pos int
}

type treapNode struct {
	left, right, parent *treapNode
	item                elem
	priority            uint64
}

type treap struct{ root *treapNode }

type rot uint8

const (
	rotR rot = iota
	rotL
)

func less(a, b elem) bool {
	if a.val != b.val {
		return cmp.Less(a.val, b.val)
	}

	return cmp.Less(a.pos, b.pos)
}

func rotate(root *treapNode, dir rot) *treapNode {
	if root == nil {
		return nil
	}

	parent := root.parent
	var pivot *treapNode

	switch dir {
	case rotR:
		pivot = root.left
		if pivot == nil {
			return root
		}

		root.left = pivot.right

		if root.left != nil {
			root.left.parent = root
		}

		pivot.right = root

	case rotL:
		pivot = root.right
		if pivot == nil {
			return root
		}

		root.right = pivot.left

		if root.right != nil {
			root.right.parent = root
		}

		pivot.left = root

	default:
		return root
	}

	root.parent = pivot
	pivot.parent = parent

	if parent != nil {
		if parent.left == root {
			parent.left = pivot
		} else {
			parent.right = pivot
		}
	}

	return pivot
}

func insert(root, node *treapNode) *treapNode {
	node.left = nil
	node.right = nil
	node.parent = nil

	if root == nil {
		return node
	}

	current := root
	var parent *treapNode

	for current != nil {
		parent = current

		if less(node.item, current.item) {
			current = current.left
		} else {
			current = current.right
		}
	}

	node.parent = parent

	if less(node.item, parent.item) {
		parent.left = node
	} else {
		parent.right = node
	}

	for node.parent != nil && node.priority > node.parent.priority {
		parent = node.parent

		if parent.left == node {
			newRoot := rotate(parent, rotR)

			if newRoot.parent == nil {
				root = newRoot
			}
		} else {
			newRoot := rotate(parent, rotL)

			if newRoot.parent == nil {
				root = newRoot
			}
		}
	}

	return root
}

func merge(left, right *treapNode) *treapNode {
	var root *treapNode
	link := &root

	var parent *treapNode

	for left != nil && right != nil {
		if left.priority > right.priority {
			*link = left
			left.parent = parent

			parent = left
			link = &left.right
			left = left.right
		} else {
			*link = right
			right.parent = parent

			parent = right
			link = &right.left
			right = right.left
		}
	}

	tail := left
	if tail == nil {
		tail = right
	}

	*link = tail

	if tail != nil {
		tail.parent = parent
	}

	return root
}

func erase(root, node *treapNode) *treapNode {
	if node == nil {
		return root
	}

	parent := node.parent
	merged := merge(node.left, node.right)

	if merged != nil {
		merged.parent = parent
	}

	if parent == nil {
		root = merged
	} else if parent.left == node {
		parent.left = merged
	} else {
		parent.right = merged
	}

	node.left = nil
	node.right = nil
	node.parent = nil

	return root
}

func (t *treap) Insert(node *treapNode) { t.root = insert(t.root, node) }
func (t *treap) Delete(node *treapNode) { t.root = erase(t.root, node) }

func (t *treap) Min() *treapNode {
	node := t.root

	for node != nil && node.left != nil {
		node = node.left
	}

	return node
}

func (t *treap) ExtractMin() *treapNode {
	node := t.Min()
	if node == nil {
		return nil
	}

	t.Delete(node)

	return node
}