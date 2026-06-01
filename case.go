package main

import (
	"strconv"
	"strings"
)

// this function handles cases
func CaseHandling(sentence string) string {
	w := strings.Fields(sentence)
	for i := 0; i < len(w); i++ {
		if i == 0 {
			continue
		}
		// it does three things
		switch w[i] {
		case "(up)":
			w[i-1] = strings.ToUpper(w[i-1])
		case "(low)":
			w[i-1] = strings.ToLower(w[i-1])
		case "(cap)":
			w[i-1] = strings.ToLower(w[i-1])
			w[i-1] = strings.Title(w[i-1])
		default:
			continue
		}
		w = append(w[:i], w[i+1:]...)

	}
	// we connect it with the last upper N
	connect := strings.Join(w, " ")
	join := strings.Fields(connect)
	for i := 0; i < len(join); i++ {
		if strings.HasPrefix(join[i], "(") && strings.HasSuffix(join[i+1], ")") {
			join[i] = join[i] + join[i+1]
		}
		if strings.HasPrefix(join[i], "(") {
			st := join[i]
			// make it clean
			st = strings.Trim(st, "()")
			part := strings.Split(st, ",")
			command := part[0]
			count := 1
			if len(part) == 2 {
				ncount := strings.TrimSpace(part[1])
				num, err := strconv.Atoi(ncount)
				if err == nil {
					count = num
				}
			}
			for j := i - count; j < i; j++ {
				if j < 0 {
					continue
				}
				// here is our command
				switch command {
				case "up":
					join[j] = strings.ToUpper(join[j])
				case "low":
					join[j] = strings.ToLower(join[j])
				case "cap":
					join[j] = strings.ToLower(join[j])
					join[j] = strings.Title(join[j])
				default:
					continue
				}
			}
			join = append(join[:i], join[i+2:]...)
		}
	}
	return strings.Join(join, " ")
}
