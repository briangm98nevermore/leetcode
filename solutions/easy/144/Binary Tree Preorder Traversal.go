package main

import (
	"fmt"
	"leetcode/internal/treeutils"
)

/*
Given the root of a binary tree, return the preorder traversal of its nodes' values.

Example 1:
Input: root = [1,null,2,3]
Output: [1,2,3]

Example 2:
Input: root = [1,2,3,4,5,null,8,null,null,6,7,9]
Output: [1,2,4,5,6,7,3,8,9]

Example 3:
Input: root = []
Output: []

Example 4:
Input: root = [1]
Output: [1]

Constraints:

    The number of nodes in the tree is in the range [0, 100].
    -100 <= Node.val <= 100

*/

func preorderTraversal(root *treeutils.TreeNode) []int {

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

		if node.Right != nil {
			queue = append(queue, node.Right)
		}

		if node.Left != nil {
			queue = append(queue, node.Left)
		}
		
	}

	return result
}

func main() {

	slice := treeutils.CreateTree([]int{1,2,3,4,5,-1,8,-1,-1,6,7,9})

	treeutils.PrintTree(slice)

	result := preorderTraversal(slice)

	fmt.Println(result)

}
