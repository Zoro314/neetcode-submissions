// Review
// Good:
//  - Stack approach is correct and the odd-length early exit is a cheap pruning step
//  - The '0' sentinel handles a closer on an empty stack without a panic
//  - Checks the stack type against the closer, so interleaved brackets like ([)] are rejected
// Could be better:
//  - equalityCounter always equals len(stack), so it is redundant; the len(stack) > 0 check already covers it
//  - range over a string decodes runes; iterating bytes is enough for ASCII brackets and avoids the rune conversion
//  - Three separate ifs per closer: a map[byte]byte from closer to opener (or a switch) is shorter and avoids the sentinel
//  - Any non-opening character is treated as a closer, so a stray letter on an empty stack would panic on the final pop (excluded by the constraints)
//  - Commented-out scratch lines at the top are dead code
// Complexity: Time O(n), Space O(n)

func isValid(s string) bool {

	if len(s)%2 != 0 {
		return false
	}

	// bracketExp := []rune(s)
	// b := []byte(s) // [104 101 108 108 111]
	stack := make([]rune, 0)
	equalityCounter := 0 // this is check that there are a balanced no. of left and right braces in the expression. avoid cases like }}}, }]) etc.
	for _, char := range s {
		if char == '{' || char == '(' || char == '[' {
			stack = append(stack, char)
			equalityCounter++
		} else {
			lastBrace := '0'
			if len(stack) > 0 {
				lastBrace = stack[len(stack)-1]
			}
			if char == '}' {
				if lastBrace != '{' {
					return false
				}
			}
			if char == ']' {
				if lastBrace != '[' {
					return false
				}
			}
			if char == ')' {
				if lastBrace != '(' {
					return false
				}
			}
			equalityCounter--
			stack = stack[:len(stack)-1]
		}
	}

	if len(stack) > 0 || equalityCounter != 0 {
		return false
	}

	return true
}