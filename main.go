package main

import (
	"sort"
	"strings"
)

func main() {
}

// 只出现一次的数字
func singleNumber(nums []int) int {
	var lands = len(nums)
	maps := make(map[int]int, lands)
	for i := range nums {
		maps[nums[i]] = maps[nums[i]] + 1
	}
	for k, v := range maps {
		if v == 1 {
			return k
		}
	}
	return 0
}

// 回文数
func isPalindrome(x int) bool {
	if x < 0 || (x%10 == 0 && x != 0) {
		return false
	}
	i := 0
	for x > i {
		i = i*10 + x%10
		x /= 10
	}
	return x == i || x == i/10
}

// 有效的括号
func isValid(s string) bool {
	if len(s)%2 != 0 {
		return false
	}
	stack := make([]rune, 0)

	bracketMap := map[rune]rune{
		')': '(',
		'}': '{',
		']': '[',
	}

	for _, char := range s {
		if char == '(' || char == '{' || char == '[' {
			stack = append(stack, char)
		} else {
			if len(stack) == 0 {
				return false
			}

			top := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if top != bracketMap[char] {
				return false
			}
		}
	}

	return len(stack) == 0
}

// 最长公共前缀
func longestCommonPrefix(strs []string) string {
	if len(strs) == 0 {
		return ""
	}

	prefix := strs[0]
	for i := 1; i < len(strs); i++ {
		for !strings.HasPrefix(strs[i], prefix) {
			prefix = prefix[:len(prefix)-1]
			if prefix == "" {
				return ""
			}
		}
	}
	return prefix
}

// 加一
func plusOne(digits []int) []int {
	n := len(digits)

	for i := n - 1; i >= 0; i-- {
		if digits[i] < 9 {
			digits[i]++
			return digits
		}
		digits[i] = 0
	}
	return append([]int{1}, digits...)
}

// 删除有序数组中的重复项
func removeDuplicatesDetailed(nums []int) int {
	if len(nums) == 0 {
		return 0
	}

	uniqueIndex := 0
	for i := 1; i < len(nums); i++ {
		if nums[i] != nums[uniqueIndex] {
			uniqueIndex++
			nums[uniqueIndex] = nums[i]
		}
	}

	return uniqueIndex + 1
}

// 合并区间
func merge(intervals [][]int) [][]int {
	if len(intervals) <= 1 {
		return intervals
	}

	sort.Slice(intervals, func(i, j int) bool {
		return intervals[i][0] < intervals[j][0]
	})

	var result [][]int
	current := intervals[0]

	for i := 1; i < len(intervals); i++ {
		if current[1] >= intervals[i][0] {
			if intervals[i][1] > current[1] {
				current[1] = intervals[i][1]
			}
		} else {
			result = append(result, current)
			current = intervals[i]
		}
	}

	return append(result, current)
}

// 两数之和
func twoSum(nums []int, target int) []int {
	for i := 0; i < len(nums)-1; i++ {
		for j := 1; j < len(nums); j++ {
			if nums[i]+nums[j] == target {
				return []int{i, j}
			}
		}
	}
	return nil
}
