package main

import "sort"

func longestCommonPrefix(strs []string) string {
	sort.Strings(strs)
	var firstValue string = strs[0]
	var lastValue string = strs[len(strs) - 1]

	i := 0
	for i < len(firstValue) && firstValue[i] == lastValue[i]{
		i ++
	}

	return firstValue[:i]

}