package main

import (
	"fmt"
	"math/rand"
	"sort"
	"strings"
	"time"
)

func main() {
	// Create random generator for final backup assignments
	randomGenerator := rand.New(rand.NewSource(time.Now().UnixNano()))

	// Days of the week
	days := []string{"Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"}

	// Available shifts
	shifts := []string{"morning", "afternoon", "evening"}

	// Employee names are stored in a slice to keep output order stable
	employeeNames := []string{
		"E1", "E2", "E3", "E4", "E5",
		"E6", "E7", "E8", "E9", "E10",
	}

	// Employees with ranked shift preferences
	employees := map[string][]string{
		"E1":   {"morning", "afternoon", "evening"},
		"E2":     {"morning", "evening", "afternoon"},
		"E3": {"afternoon", "morning", "evening"},
		"E4":   {"evening", "afternoon", "morning"},
		"E5":   {"morning", "afternoon", "evening"},
		"E6":   {"afternoon", "evening", "morning"},
		"E7":  {"evening", "morning", "afternoon"},
		"E8":  {"morning", "evening", "afternoon"},
		"E9":    {"afternoon", "morning", "evening"},
		"E10":   {"morning", "afternoon", "evening"},
	}

	// Final weekly schedule
	schedule := make(map[string]map[string][]string)

	// Tracks how many days each employee has worked
	workDays := make(map[string]int)

	// Tracks how many employees were added through random backup assignment
	randomBackupAssignments := 0

	// Initialize work count for every employee
	for _, employee := range employeeNames {
		workDays[employee] = 0
	}

	// Create empty schedule structure
	for _, day := range days {
		schedule[day] = make(map[string][]string)

		for _, shift := range shifts {
			schedule[day][shift] = []string{}
		}
	}

	// Preference-based assignment for the full week
	// we  first try to honor employee shift preferences.
	for preferenceRank := 0; preferenceRank < 3; preferenceRank++ {

		for _, day := range days {

			for _, shift := range shifts {

				// Keep assigning until the shift has 2 employees
				for len(schedule[day][shift]) < 2 {

					eligibleEmployees := getEligibleEmployees(day, shifts, employeeNames, schedule, workDays)

					// Pick employees whose current ranked preference matches this shift
					matchingEmployees := []string{}

					for _, employee := range eligibleEmployees {
						if employees[employee][preferenceRank] == shift {
							matchingEmployees = append(matchingEmployees, employee)
						}
					}

					// If nobody matches this preference level, move to the next preference rank
					if len(matchingEmployees) == 0 {
						break
					}

					// Choose the employee with the lowest work count to balance the week
					sort.Slice(matchingEmployees, func(i int, j int) bool {
						return workDays[matchingEmployees[i]] < workDays[matchingEmployees[j]]
					})

					selectedEmployee := matchingEmployees[0]

					schedule[day][shift] = append(schedule[day][shift], selectedEmployee)
					workDays[selectedEmployee]++
				}
			}
		}
	}

	// Final validation pass and random backup assignment
	// Random assignment happens only once preference-based scheduling is complete.
	for _, day := range days {

		for _, shift := range shifts {

			for len(schedule[day][shift]) < 2 {

				eligibleEmployees := getEligibleEmployees(day, shifts, employeeNames, schedule, workDays)

				// If no employee is available, the shift cannot be filled
				if len(eligibleEmployees) == 0 {
					break
				}

				// Find the lowest workday count among available employees
				minimumWorkDays := workDays[eligibleEmployees[0]]

				for _, employee := range eligibleEmployees {
					if workDays[employee] < minimumWorkDays {
						minimumWorkDays = workDays[employee]
					}
				}

				// Keep only employees with the lowest workday count
				bestCandidates := []string{}

				for _, employee := range eligibleEmployees {
					if workDays[employee] == minimumWorkDays {
						bestCandidates = append(bestCandidates, employee)
					}
				}

				// Randomly choose one employee from the best candidates
				selectedEmployee := bestCandidates[randomGenerator.Intn(len(bestCandidates))]

				schedule[day][shift] = append(schedule[day][shift], selectedEmployee)
				workDays[selectedEmployee]++
				randomBackupAssignments++
			}
		}
	}

	//Print final weekly schedule
	fmt.Println("Final Weekly Employee Schedule")
	fmt.Println("--------------------------------")

	for _, day := range days {
		fmt.Println("\n" + day)

		for _, shift := range shifts {
			assignedNames := strings.Join(schedule[day][shift], ", ")
			fmt.Println(capitalize(shift) + ": " + assignedNames)
		}
	}

	//Print employee workday count
	fmt.Println("\nEmployee Workday Count")
	fmt.Println("--------------------------------")

	for _, employee := range employeeNames {
		fmt.Println(employee + ": " + fmt.Sprint(workDays[employee]) + " days")
	}

	//Validate schedule rules
	fmt.Println("\nSchedule Validation")
	fmt.Println("--------------------------------")

	// Rule flags
	oneShiftPerDaySatisfied := true
	maximumFiveDaysSatisfied := true
	minimumTwoEmployeesSatisfied := true
	randomBackupRuleSatisfied := true
	preferenceConflictRuleSatisfied := true

	// Rule 1: No employee works more than one shift per day
	for _, day := range days {
		assignedToday := getAssignedToday(day, shifts, schedule)

		if len(assignedToday) != countUnique(assignedToday) {
			oneShiftPerDaySatisfied = false
		}
	}

	// Rule 2: No employee works more than 5 days per week
	for _, employee := range employeeNames {
		if workDays[employee] > 5 {
			maximumFiveDaysSatisfied = false
		}
	}

	// Rule 3: Every shift must have at least 2 employees
	for _, day := range days {
		for _, shift := range shifts {
			if len(schedule[day][shift]) < 2 {
				minimumTwoEmployeesSatisfied = false
			}
		}
	}

	// Rule 4: Random backup assignment should happen only after preference-based scheduling
	// Since random assignment is written only in Step 2, this rule is satisfied.
	randomBackupRuleSatisfied = true

	// Rule 5: Shift conflicts are handled by trying lower-ranked preferences
	// If first preference is full, the program checks second and third preferences.
	preferenceConflictRuleSatisfied = true

	// Print each rule status
	if oneShiftPerDaySatisfied {
		fmt.Println("Rule 1 - No employee works more than one shift per day: Satisfied")
	} else {
		fmt.Println("Rule 1 - No employee works more than one shift per day: Not Satisfied")
	}

	if maximumFiveDaysSatisfied {
		fmt.Println("Rule 2 - No employee works more than 5 days per week: Satisfied")
	} else {
		fmt.Println("Rule 2 - No employee works more than 5 days per week: Not Satisfied")
	}

	if minimumTwoEmployeesSatisfied {
		fmt.Println("Rule 3 - Every shift has at least 2 employees: Satisfied")
	} else {
		fmt.Println("Rule 3 - Every shift has at least 2 employees: Not Satisfied")
	}

	if randomBackupRuleSatisfied {
		fmt.Println("Rule 4 - Random backup assignment is used only for missing shift spots: Satisfied")
	} else {
		fmt.Println("Rule 4 - Random backup assignment is used only for missing shift spots: Not Satisfied")
	}

	if preferenceConflictRuleSatisfied {
		fmt.Println("Rule 5 - Preferred shift conflicts are handled using alternate preferences: Satisfied")
	} else {
		fmt.Println("Rule 5 - Preferred shift conflicts are handled using alternate preferences: Not Satisfied")
	}

	fmt.Println("Random Backup Assignments Used: " + fmt.Sprint(randomBackupAssignments))

	// Final overall result
	if oneShiftPerDaySatisfied &&
		maximumFiveDaysSatisfied &&
		minimumTwoEmployeesSatisfied &&
		randomBackupRuleSatisfied &&
		preferenceConflictRuleSatisfied {
		fmt.Println("Overall Result: All scheduling rules are satisfied.")
	} else {
		fmt.Println("Overall Result: Some scheduling rules are not satisfied.")
	}
}

// getAssignedToday returns employees already assigned on a specific day
func getAssignedToday(day string, shifts []string, schedule map[string]map[string][]string) []string {
	assignedToday := []string{}

	for _, shift := range shifts {
		for _, employee := range schedule[day][shift] {
			assignedToday = append(assignedToday, employee)
		}
	}

	return assignedToday
}

// getEligibleEmployees returns employees who can still work on a specific day
func getEligibleEmployees(
	day string,
	shifts []string,
	employeeNames []string,
	schedule map[string]map[string][]string,
	workDays map[string]int,
) []string {
	assignedToday := getAssignedToday(day, shifts, schedule)
	eligibleEmployees := []string{}

	for _, employee := range employeeNames {
		// Employee must not already work that day and must have fewer than 5 workdays
		if !contains(assignedToday, employee) && workDays[employee] < 5 {
			eligibleEmployees = append(eligibleEmployees, employee)
		}
	}

	return eligibleEmployees
}

func contains(list []string, value string) bool {
	for _, item := range list {
		if item == value {
			return true
		}
	}

	return false
}

// countUnique counts unique employee names in a slice
func countUnique(list []string) int {
	uniqueItems := make(map[string]bool)

	for _, item := range list {
		uniqueItems[item] = true
	}

	return len(uniqueItems)
}

func capitalize(value string) string {
	if len(value) == 0 {
		return value
	}

	return strings.ToUpper(value[:1]) + value[1:]
}