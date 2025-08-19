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
