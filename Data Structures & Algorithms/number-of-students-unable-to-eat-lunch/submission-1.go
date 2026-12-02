func countStudents(students []int, sandwiches []int) int {
	
	for len(students) > 0 {
		currentSandwich := sandwiches[0]
		currentStudent := students[0]

		if currentSandwich == currentStudent {
			// student likes the sandwich
			students = students[1:]
			// index 0 is the top of the stack as per the problem description.
			sandwiches = sandwiches[1:]
		}else{
			// check if none of the students can take it, if so, return
			canTake := false
			for _, val := range students {
				if val == currentSandwich {
					// there is still a student who can take the sandwich
					canTake = true
					break
				}
			}

			if !canTake {
				return len(students)
			}

			// students goes to the back of the queue
			students = students[1:]
			students = append(students, currentStudent)
		}
		fmt.Println(students)
	}

	return len(students)
}
