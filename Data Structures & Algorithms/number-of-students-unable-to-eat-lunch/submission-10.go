// Review
// Good:
//  - Counts students per preference up front, so detecting a stalemate is O(1) instead of rescanning the queue
//  - Returns as soon as the front sandwich has no remaining takers
//  - Comment explains why the counts matter
// Could be better:
//  - Still simulates the queue rotation, which is O(n^2) in the worst case (e.g. students 1..1 0..0 with alternating sandwiches rotate about n times per sandwich)
//  - No simulation is needed: for each sandwich in order, if its count is 0 return the number of students left, otherwise decrement it. That is O(n) time and O(1) space and never touches the queue
//  - A map for two keys is overkill; [2]int is faster and clearer
//  - Typo in the comment (time-complx)
// Complexity: Time O(n^2) worst case, Space O(1) (map of 2 keys); counts-only version is O(n) time, O(1) space

func countStudents(students []int, sandwiches []int) int {
	
	// To detect if none of the students in the queue can take a sandwich, we will have to run a loop again
	// which will increase the time-complx to O(n^2), to avoid that, maintain a count of students who want 0 and students who want 1.
	studentMap := map[int]int{}
	for _, value := range students {
		studentMap[value]++
	}

	for len(students) > 0 {
		currentSandwich := sandwiches[0]
		currentStudent := students[0]

		if currentSandwich == currentStudent {
			// student likes the sandwich
			students = students[1:]
			// index 0 is the top of the stack as per the problem description.
			sandwiches = sandwiches[1:]
			// reduce a student from the sandwich preference map
			studentMap[currentSandwich]--
		}else{
			// check if none of the students can take it, if so, return
			if studentMap[currentSandwich] == 0 {
				return len(students)
			}

			// students goes to the back of the queue, so the next student can take the sandwich
			students = students[1:]
			students = append(students, currentStudent)
		}
		// fmt.Println(students)
	}

	return len(students)
}
