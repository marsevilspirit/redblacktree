package redblacktree

// Color 定义节点颜色
type Color bool

const (
	RED   Color = true
	BLACK Color = false
)

// Node 定义红黑树的节点
type Node struct {
	Key int
	// Value  interface{} // 可以存储任意类型的值，这里简化为只用 Key
	Color  Color
	Left   *Node
	Right  *Node
	Parent *Node
}

// RedBlackTree 定义红黑树
type RedBlackTree struct {
	Root *Node
	NIL  *Node // 哨兵节点，代表所有叶子节点
}

// NewRedBlackTree 初始化一棵新的红黑树
func NewRedBlackTree() *RedBlackTree {
	// 初始化哨兵节点 NIL
	// 它的颜色是黑色，其他字段可以是任意值
	nilNode := &Node{
		Color: BLACK,
	}

	return &RedBlackTree{
		Root: nilNode, // 初始时，根节点就是 NIL
		NIL:  nilNode,
	}
}

// leftRotate 对节点 x 进行左旋
func (t *RedBlackTree) leftRotate(x *Node) {
	y := x.Right // 1. 将 y 设置为 x 的右子节点

	// 2. 将 y 的左子树 B 变成 x 的右子树
	x.Right = y.Left
	if y.Left != t.NIL {
		y.Left.Parent = x
	}

	// 3. 链接 x 的父节点到 y
	y.Parent = x.Parent
	if x.Parent == t.NIL { // 如果 x 是根节点
		t.Root = y
	} else if x == x.Parent.Left {
		x.Parent.Left = y
	} else {
		x.Parent.Right = y
	}

	// 4. 将 x 设为 y 的左子节点
	y.Left = x
	x.Parent = y
}

// rightRotate 对节点 y 进行右旋
func (t *RedBlackTree) rightRotate(y *Node) {
	x := y.Left // 1. 将 x 设置为 y 的左子节点

	// 2. 将 x 的右子树 B 变成 y 的左子树
	y.Left = x.Right
	if x.Right != t.NIL {
		x.Right.Parent = y
	}

	// 3. 链接 y 的父节点到 x
	x.Parent = y.Parent
	if y.Parent == t.NIL { // 如果 y 是根节点
		t.Root = x
	} else if y == y.Parent.Left {
		y.Parent.Left = x
	} else {
		y.Parent.Right = x
	}

	// 4. 将 y 设为 x 的右子节点
	x.Right = y
	y.Parent = x
}

// Insert 插入一个新的键值对
func (t *RedBlackTree) Insert(key int) {
	// 创建一个新节点 z
	z := &Node{
		Key:    key,
		Color:  RED, // 新节点总是红色的
		Left:   t.NIL,
		Right:  t.NIL,
		Parent: t.NIL,
	}

	y := t.NIL
	x := t.Root

	// 1. 像普通 BST 一样找到插入位置
	for x != t.NIL {
		y = x
		if z.Key < x.Key {
			x = x.Left
		} else {
			x = x.Right
		}
	}

	z.Parent = y
	if y == t.NIL { // 树是空的
		t.Root = z
	} else if z.Key < y.Key {
		y.Left = z
	} else {
		y.Right = z
	}

	// 2. 调用修复函数
	t.insertFixup(z)
}

// insertFixup 保持红黑树的性质
func (t *RedBlackTree) insertFixup(z *Node) {
	// 循环直到 z.Parent 不是红色（或者z是根）
	for z.Parent.Color == RED {
		// --- 父节点是祖父节点的左子节点 ---
		if z.Parent == z.Parent.Parent.Left {
			uncle := z.Parent.Parent.Right // 叔叔节点

			// **情况 1: 叔叔是红色**
			if uncle.Color == RED {
				z.Parent.Color = BLACK      // 父节点变黑
				uncle.Color = BLACK         // 叔叔变黑
				z.Parent.Parent.Color = RED // 祖父变红
				z = z.Parent.Parent         // 将 z 移到祖父节点，继续向上检查
			} else { // **叔叔是黑色**
				// **情况 2: z 是右子节点 (形成 "内侧" 三角形)**
				if z == z.Parent.Right {
					z = z.Parent
					t.leftRotate(z) // 对父节点左旋，转换成情况3
				}

				// **情况 3: z 是左子节点 (形成 "外侧" 直线)**
				z.Parent.Color = BLACK         // 父节点变黑
				z.Parent.Parent.Color = RED    // 祖父变红
				t.rightRotate(z.Parent.Parent) // 对祖父节点右旋
			}
		} else { // --- 父节点是祖父节点的右子节点 (与上面对称) ---
			uncle := z.Parent.Parent.Left // 叔叔节点

			// **情况 1: 叔叔是红色**
			if uncle.Color == RED {
				z.Parent.Color = BLACK
				uncle.Color = BLACK
				z.Parent.Parent.Color = RED
				z = z.Parent.Parent
			} else {
				// **情况 2: z 是左子节点**
				if z == z.Parent.Left {
					z = z.Parent
					t.rightRotate(z)
				}
				// **情况 3: z 是右子节点**
				z.Parent.Color = BLACK
				z.Parent.Parent.Color = RED
				t.leftRotate(z.Parent.Parent)
			}
		}
	}

	// 最后，确保根节点是黑色的 (规则 2)
	t.Root.Color = BLACK
}

// InOrderTraverse 中序遍历
func (t *RedBlackTree) InOrderTraverse(node *Node, result *[]int) {
	if node != t.NIL {
		t.InOrderTraverse(node.Left, result)
		*result = append(*result, node.Key)
		t.InOrderTraverse(node.Right, result)
	}
}

// GetSortedKeys 返回中序遍历结果
func (t *RedBlackTree) GetSortedKeys() []int {
	var result []int
	t.InOrderTraverse(t.Root, &result)
	return result
}

// transplant 用另一棵子树 v 替换子树 u
func (t *RedBlackTree) transplant(u, v *Node) {
	if u.Parent == t.NIL {
		t.Root = v
	} else if u == u.Parent.Left {
		u.Parent.Left = v
	} else {
		u.Parent.Right = v
	}
	v.Parent = u.Parent
}

// treeMinimum 查找以 node 为根的子树中的最小节点
func (t *RedBlackTree) treeMinimum(node *Node) *Node {
	for node.Left != t.NIL {
		node = node.Left
	}
	return node
}

// Search 查找具有给定键的节点
func (t *RedBlackTree) Search(key int) *Node {
	node := t.Root
	for node != t.NIL && key != node.Key {
		if key < node.Key {
			node = node.Left
		} else {
			node = node.Right
		}
	}
	return node
}

// Delete 删除一个节点
func (t *RedBlackTree) Delete(key int) {
	z := t.Search(key)
	if z == t.NIL {
		// 节点不存在，直接返回
		return
	}

	var x *Node // x 是顶替上来的节点
	y := z      // y 是最终要被删除或移走的节点
	yOriginalColor := y.Color

	if z.Left == t.NIL {
		x = z.Right
		t.transplant(z, z.Right)
	} else if z.Right == t.NIL {
		x = z.Left
		t.transplant(z, z.Left)
	} else {
		// z 有两个子节点
		y = t.treeMinimum(z.Right) // 找到 z 的后继 y
		yOriginalColor = y.Color
		x = y.Right

		if y.Parent == z {
			// 如果 y 是 z 的直接子节点
			x.Parent = y // 即使 x 是 NIL，也要设置其父节点
		} else {
			t.transplant(y, y.Right)
			y.Right = z.Right
			y.Right.Parent = y
		}

		t.transplant(z, y)
		y.Left = z.Left
		y.Left.Parent = y
		y.Color = z.Color
	}

	// 如果删除的是黑色节点，则需要修复
	if yOriginalColor == BLACK {
		t.deleteFixup(x)
	}
}

// deleteFixup 修复删除操作后可能被破坏的红黑树性质
func (t *RedBlackTree) deleteFixup(x *Node) {
	// 只要 x 不是根节点，且 x 是“双重黑”
	for x != t.Root && x.Color == BLACK {
		// 如果 x 是其父节点的左子节点
		if x == x.Parent.Left {
			w := x.Parent.Right // w 是 x 的兄弟节点

			// **情况 1: x 的兄弟 w 是红色的**
			if w.Color == RED {
				w.Color = BLACK        // 将 w 涂成黑色
				x.Parent.Color = RED   // 将父节点涂成红色
				t.leftRotate(x.Parent) // 对父节点进行左旋
				w = x.Parent.Right     // 更新 w 为 x 的新兄弟
			}

			// **情况 2: w 是黑色的，且 w 的两个子节点都是黑色的**
			if w.Left.Color == BLACK && w.Right.Color == BLACK {
				w.Color = RED // 将 w 涂成红色
				x = x.Parent  // 将双重黑问题上移给父节点
			} else {
				// **情况 3: w 是黑色的，w 的左子是红色，右子是黑色**
				if w.Right.Color == BLACK {
					w.Left.Color = BLACK // w 左子变黑
					w.Color = RED        // w 变红
					t.rightRotate(w)     // 对 w 右旋
					w = x.Parent.Right   // 更新 w
				}

				// **情况 4: w 是黑色的，w 的右子是红色的**
				w.Color = x.Parent.Color
				x.Parent.Color = BLACK
				w.Right.Color = BLACK
				t.leftRotate(x.Parent)
				x = t.Root // 修复完成，将 x 指向根节点以结束循环
			}
		} else { // 对称情况：x 是其父节点的右子节点
			w := x.Parent.Left // w 是 x 的兄弟节点

			// **情况 1: x 的兄弟 w 是红色的**
			if w.Color == RED {
				w.Color = BLACK
				x.Parent.Color = RED
				t.rightRotate(x.Parent)
				w = x.Parent.Left
			}

			// **情况 2: w 是黑色的，且 w 的两个子节点都是黑色的**
			if w.Left.Color == BLACK && w.Right.Color == BLACK {
				w.Color = RED
				x = x.Parent
			} else {
				// **情况 3: w 是黑色的，w 的右子是红色，左子是黑色**
				if w.Left.Color == BLACK {
					w.Right.Color = BLACK
					w.Color = RED
					t.leftRotate(w)
					w = x.Parent.Left
				}

				// **情况 4: w 是黑色的，w 的左子是红色的**
				w.Color = x.Parent.Color
				x.Parent.Color = BLACK
				w.Left.Color = BLACK
				t.rightRotate(x.Parent)
				x = t.Root
			}
		}
	}
	x.Color = BLACK // 确保根节点或退出循环的节点是黑色的
}
