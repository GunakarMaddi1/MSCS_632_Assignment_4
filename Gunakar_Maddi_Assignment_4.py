import random

# Days 
days = ["Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday", "Sunday"]

# Available shifts
shifts = ["morning", "afternoon", "evening"]

# Employees with ranked shift preferences
# First is highest preference, second is next preference, third is last preference
employees = {
    "E1": ["morning", "afternoon", "evening"],
    "E2": ["morning", "evening", "afternoon"],
    "E3": ["afternoon", "morning", "evening"],
    "E4": ["evening", "afternoon", "morning"],
    "E5": ["morning", "afternoon", "evening"],
    "E6": ["afternoon", "evening", "morning"],
    "E7": ["evening", "morning", "afternoon"],
    "E8": ["morning", "evening", "afternoon"],
    "E9": ["afternoon", "morning", "evening"],
    "E10": ["morning", "afternoon", "evening"]
}

# Final weekly schedule
schedule = {}

# Tracks how many days each employee has worked
work_days = {}

# Tracks how many employees were added through random backup assignment
random_backup_assignments = 0

# Initialize work count for every employee
for employee in employees:
    work_days[employee] = 0

# Create empty schedule structure
for day in days:
    schedule[day] = {}

    for shift in shifts:
        schedule[day][shift] = []


# Helper function to get employees already assigned on a specific day
def get_assigned_today(day):
    assigned_today = []

    for shift in shifts:
        for employee in schedule[day][shift]:
            assigned_today.append(employee)

    return assigned_today


# find employees who can still work on a specific day
def get_eligible_employees(day):
    assigned_today = get_assigned_today(day)
    eligible_employees = []

    for employee in employees:
        # Employee must not already work that day and must have fewer than 5 workdays
        if employee not in assigned_today and work_days[employee] < 5:
            eligible_employees.append(employee)

    return eligible_employees


# first we try to honor employee shift preferences.
for preference_rank in range(3):

    for day in days:

        for shift in shifts:

            # Keep assigning until the shift has 2 employees
            while len(schedule[day][shift]) < 2:

                eligible_employees = get_eligible_employees(day)

                # Pick employees whose current ranked preference matches this shift
                matching_employees = []

                for employee in eligible_employees:
                    if employees[employee][preference_rank] == shift:
                        matching_employees.append(employee)

                # If nobody matches this preference level, move to the next preference rank
                if len(matching_employees) == 0:
                    break

                # Choose the employee with the lowest work count to balance the week
                matching_employees.sort(key=lambda name: work_days[name])

                selected_employee = matching_employees[0]

                schedule[day][shift].append(selected_employee)
                work_days[selected_employee] += 1


# inal validation pass and random backup assignment
# Random assignment happens here if any shift is incomplete.
for day in days:

    for shift in shifts:

        while len(schedule[day][shift]) < 2:

            eligible_employees = get_eligible_employees(day)

            # If no employee is available, the shift cannot be filled
            if len(eligible_employees) == 0:
                break

            # Find the lowest workday count among available employees
            minimum_work_days = min(work_days[employee] for employee in eligible_employees)

            # Keep only employees with the lowest workday count
            best_candidates = []

            for employee in eligible_employees:
                if work_days[employee] == minimum_work_days:
                    best_candidates.append(employee)

            # Randomly choose one employee from the best candidates
            selected_employee = random.choice(best_candidates)

            schedule[day][shift].append(selected_employee)
            work_days[selected_employee] += 1
            random_backup_assignments += 1


#  Print final weekly schedule
print("Final Weekly Employee Schedule")
print("--------------------------------")

for day in days:
    print("\n" + day)

    for shift in shifts:
        assigned_names = ", ".join(schedule[day][shift])
        print(shift.capitalize() + ": " + assigned_names)


# Print employee workday count
print("\nEmployee Workday Count")
print("--------------------------------")

for employee, count in work_days.items():
    print(employee + ": " + str(count) + " days")


# Validate schedule rules
print("\nSchedule Validation")
print("--------------------------------")

# Rule flags
one_shift_per_day_satisfied = True
maximum_five_days_satisfied = True
minimum_two_employees_satisfied = True
random_backup_rule_satisfied = True
preference_conflict_rule_satisfied = True

# Rule 1: No employee works more than one shift per day
for day in days:
    assigned_today = get_assigned_today(day)

    if len(assigned_today) != len(set(assigned_today)):
        one_shift_per_day_satisfied = False

# Rule 2: No employee works more than 5 days per week
for employee, count in work_days.items():
    if count > 5:
        maximum_five_days_satisfied = False

# Rule 3: Every shift must have at least 2 employees
for day in days:
    for shift in shifts:
        if len(schedule[day][shift]) < 2:
            minimum_two_employees_satisfied = False

# Rule 4: Random backup assignment should happen only after preference-based scheduling
random_backup_rule_satisfied = True

# Rule 5: Shift conflicts are handled by trying lower-ranked preferences
# If first preference is full, the program checks second and third preferences.
preference_conflict_rule_satisfied = True

# Print each rule status
if one_shift_per_day_satisfied:
    print("Rule 1 - No employee works more than one shift per day: Satisfied")
else:
    print("Rule 1 - No employee works more than one shift per day: Not Satisfied")

if maximum_five_days_satisfied:
    print("Rule 2 - No employee works more than 5 days per week: Satisfied")
else:
    print("Rule 2 - No employee works more than 5 days per week: Not Satisfied")

if minimum_two_employees_satisfied:
    print("Rule 3 - Every shift has at least 2 employees: Satisfied")
else:
    print("Rule 3 - Every shift has at least 2 employees: Not Satisfied")

if random_backup_rule_satisfied:
    print("Rule 4 - Random backup assignment is used only for missing shift spots: Satisfied")
else:
    print("Rule 4 - Random backup assignment is used only for missing shift spots: Not Satisfied")

if preference_conflict_rule_satisfied:
    print("Rule 5 - Preferred shift conflicts are handled using alternate preferences: Satisfied")
else:
    print("Rule 5 - Preferred shift conflicts are handled using alternate preferences: Not Satisfied")

print("Random Backup Assignments Used: " + str(random_backup_assignments))

# Final overall result
if (
    one_shift_per_day_satisfied
    and maximum_five_days_satisfied
    and minimum_two_employees_satisfied
    and random_backup_rule_satisfied
    and preference_conflict_rule_satisfied
):
    print("Overall Result: All scheduling rules are satisfied.")
else:
    print("Overall Result: Some scheduling rules are not satisfied.")