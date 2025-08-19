package main

import (
	"fmt"

	"github.com/marsevilspirit/redblacktree"
)

func main() {
	// 创建一棵红黑树
	rbTree := redblacktree.NewRedBlackTree()

	// 插入一些数据
	keys := []int{10, 20, 30, 15, 25, 5, 1, 40}
	fmt.Println("待插入的序列:", keys)

	for _, key := range keys {
		rbTree.Insert(key)
	}

	// 打印中序遍历结果，验证其 BST 特性
	sortedKeys := rbTree.GetSortedKeys()
	fmt.Println("中序遍历结果:", sortedKeys)

	// 你可以在这里打断点，查看 rbTree.Root 的结构和颜色，
	// 来验证红黑树的5条规则是否得到满足。
}
