package main

// pc[i] is the population count of i.
var pc [256]byte

func init() {
	for i := range pc {
		pc[i] = pc[i/2] + byte(i&1)
	}
}

// PopCount returns the population count (number of set bits) of x.
func PopCount(x uint) int {
	var sum byte
	for i := range wordSize / 8 {
		sum += pc[byte(x>>(i*8))]
	}
	return int(sum)
}
