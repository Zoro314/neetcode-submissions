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
