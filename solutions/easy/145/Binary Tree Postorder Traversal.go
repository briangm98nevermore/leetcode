package main

import (
	"fmt"
	"leetcode/internal/treeutils"
) 

/*
	Given the root of a binary tree, return the postorder traversal of its nodes' 
	values. 

	Example 1:
	Input: root = [1,null,2,3]
	Output: [3,2,1]

	Example 2:
	Input: root = [1,2,3,4,5,null,8,null,null,6,7,9]
	Output: [4,6,7,5,2,9,8,3,1]

	Example 3:
	Input: root = []
	Output: []

	Example 4:
	Input: root = [1]
	Output: [1] 

	Constraints:

		The number of the nodes in the tree is in the range [0, 100].
		-100 <= Node.val <= 100

	
	Follow up: Recursive solution is trivial, could you do it iteratively?
*/

func postorderTraversal(root *treeutils.TreeNode) []int {

    if root == nil {
		return []int{}
	}

	if root.Left == nil && root.Right == nil {
		return []int{root.Val}
	}

	result := []int{}
	queue := []*treeutils.TreeNode{root}

	for len(queue) > 0 {

		node := queue[len(queue) - 1]
		result = append(result, node.Val)
		queue = queue[:len(queue) - 1]

		if node.Left != nil {
			queue = append(queue, node.Left)
		}

		if node.Right != nil {
			queue = append(queue, node.Right)
		}
		
	}

	list := []int{}

	for i := len(result) - 1; i >= 0; i-- {
		list = append(list, result[i])
	}

	return list
}

func main() {

	slice := treeutils.CreateTree([]int{1,-1,2,3})

	treeutils.PrintTree(slice)

	result := postorderTraversal(slice)

	fmt.Println(result)

}