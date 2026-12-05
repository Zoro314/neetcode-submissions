// Review
// Good:
//  - Stack is the right structure: C pops, D and + only read the top one or two records
//  - Comments tie the choice to the problem statement (every score is recorded and ops act on the records)
//  - switch on the op keeps the four cases flat and readable
// Could be better:
//  - strconv.Atoi error is dropped; safe only because the input is guaranteed valid
//  - Final sum pass is separate; a running total adjusted on each op avoids it (minor)
//  - lastRecordedScore1/2 are noisy names; n := len(scorebook) plus scorebook[n-1], scorebook[n-2] reads better
// Complexity: Time O(n), Space O(n)

// https://neetcode.io/problems/baseball-game/question
func calPoints(operations []string) int {

	points := 0
	// the problem states that all scores must be recorded. The ops are applied on the records, not a single score.
	// we will need an ordered array / stack to track the ordered scores
	scorebook := make([]int, 0)

	for _, op := range operations {

		switch op {
		case "C":
			// clear the last score - pop the stack
			scorebook = scorebook[:len(scorebook)-1]
		case "D":
			// double the last recorded score
			lastRecordedScore := scorebook[len(scorebook)-1]
			scorebook = append(scorebook, 2*lastRecordedScore)
		case "+":
			lastRecordedScore1 := scorebook[len(scorebook)-1]
			lastRecordedScore2 := scorebook[len(scorebook)-2]
			scorebook = append(scorebook, lastRecordedScore1+lastRecordedScore2)
		default:
			// this has to be an integer, since the problem states that all ops are valid.
			// just insert it in.
			num, _ := strconv.Atoi(op)
			scorebook = append(scorebook, num)
		}
	}

	for _, val := range scorebook {
		points += val
	}

	return points
}