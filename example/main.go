package main

import (
	"fmt"

	"github.com/marsevilspirit/redblacktree"
)

func main() {
	rbTree := redblacktree.NewRedBlackTree()
	keys := []int{10, 20, 30, 15, 25, 5, 1, 40, 50, 60}

	fmt.Println("待插入的序列:", keys)
	for _, key := range keys {
		rbTree.Insert(key)
	}

	fmt.Println("插入后的中序遍历:", rbTree.GetSortedKeys())
	fmt.Println("--------------------")

	// --- 测试删除 ---
	deleteKeys := []int{1, 30, 10}
	fmt.Println("待删除的序列:", deleteKeys)

	for _, key := range deleteKeys {
		fmt.Printf("删除 %d 后...\n", key)
		rbTree.Delete(key)
		fmt.Println("中序遍历结果:", rbTree.GetSortedKeys())
	}

	fmt.Println("--------------------")
	fmt.Println("最终的中序遍历:", rbTree.GetSortedKeys())
}
