package main

import (
	"fmt"
	"strings"
)

// wordCount 统计一段文本中每个单词出现的次数（按空白切分，忽略大小写）。
func wordCount(text string) map[string]int {
	counts := make(map[string]int)
	for _, word := range strings.Fields(strings.ToLower(text)) {
		word = strings.Trim(word, ".,!?;:")
		if word != "" {
			counts[word]++
		}
	}
	return counts
}

func main() {
	fmt.Println(wordCount("Go is simple, go is fast."))
}
