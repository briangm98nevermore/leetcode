package main

import (
	"fmt"
)

/*
Given an array nums of size n, return the majority element.

The majority element is the element that appears more than ⌊n / 2⌋ times. 
You may assume that the majority element always exists in the array. 

Example 1:
Input: nums = [3,2,3]
Output: 3

Example 2:
Input: nums = [2,2,1,1,1,2,2]
Output: 2 

Constraints:

    n == nums.length
    1 <= n <= 5 * 104
    -109 <= nums[i] <= 109
    The input is generated such that a majority element will exist in the array.

 
Follow-up: Could you solve the problem in linear time and in O(1) space?
*/

func majorityElement(nums []int) int {

	candidate, count := nums[0], 0

	for v := range nums {

		if count == 0{
			candidate = nums[v]
			count ++
		}else if nums[v] == candidate {
			count ++
		}else{
			count --
		}
	}

    return candidate
}

func main() {

	nums := []int{3,3,2}

	result := majorityElement(nums)

	fmt.Println(result)
}
