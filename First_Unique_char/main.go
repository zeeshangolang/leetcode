package main

func firstUniqChar(s string) int {
	newarr := make([]byte, 0)
	newmap := make(map[byte]int)

	for i := 0; i < len(s); i++ {
		newmap[s[i]]++

	}
	for i := 0; i < len(s); i++ {
		if newmap[s[i]] >= 2 {
			delete(newmap, s[i])
		}
	}
	for key, _ := range newmap {
		newarr = append(newarr, key)
	}
	for i := 0; i < len(s); i++ {
		for j := 0; j < len(newarr); j++ {
			if s[i] == newarr[j] {
				return i

			}
		}
	}
	return -1
}
