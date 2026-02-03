package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// 1) Print the required startup header
	fmt.Println("--- Weather Station ---")

	// 2) Mapping from ID -> internal key (given in the task)
	idToKey := map[int]string{
		1:  "airTemp",
		2:  "airPressure",
		7:  "precipitation",
		11: "windSpeed",
		12: "windDirection",
		13: "humidity",
		14: "dewPoint",
		15: "soilMoisture",
		22: "cloudCover",
	}

	// 3) print values in ascending ID order on "get"
	orderedIDs := []int{1, 2, 7, 11, 12, 13, 14, 15, 22}

	// 4) State: store current sensor values.
	//    nil means NULL (missing).
	state := make(map[int]*string)

	// 5) Initial state must be all NULL
	for _, id := range orderedIDs {
		state[id] = nil
	}

	// 6) Read commands from stdin line-by-line
	scanner := bufio.NewScanner(os.Stdin)

	for scanner.Scan() {
		// 7) Read one input line and trim spaces/newlines
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			// Invalid/empty line -> ignore (as required)
			continue
		}

		// 8) Handle the special commands first: get, clear, exit
		switch line {
		case "get":
			printState(orderedIDs, idToKey, state)
			continue
		case "clear":
			// Reset all fields back to NULL
			for _, id := range orderedIDs {
				state[id] = nil
			}
			continue
		case "exit":
			fmt.Println("Exiting...")
			return
		}

		// 9) Otherwise it should be a data update: "id,value"
		parts := strings.Split(line, ",")
		if len(parts) != 2 {
			// Invalid line format -> ignore
			continue
		}

		// 10) Parse ID (first column)
		idStr := strings.TrimSpace(parts[0])
		id, err := strconv.Atoi(idStr)
		if err != nil {
			// Invalid ID -> ignore
			continue
		}

		// 11) Ignore IDs that are not in the table
		if _, ok := idToKey[id]; !ok {
			continue
		}

		// 12) Parse value (second column): float OR NULL
		valStr := strings.TrimSpace(parts[1])

		if valStr == "NULL" {
			// Set to missing
			state[id] = nil
			continue
		}

		// 13) Otherwise parse float
	/* 	v, err := strconv.ParseFloat(valStr, 64)
		if err != nil {
			// Invalid float -> ignore
			continue
			} */

		// 14) Store it in state (need a variable address to take &v)

		clean := normalizeNumberString(valStr)
v := clean
state[id] = &v

	}

	// 15) If scanner ends or errors, we just stop (no extra output required)
}
func normalizeNumberString(s string) string {
	// Remove trailing zeros after decimal:
	// "180.0" -> "180"
	// "65.00" -> "65"
	// "1013.2500" -> "1013.25"
	if strings.Contains(s, ".") {
		s = strings.TrimRight(s, "0")
		s = strings.TrimRight(s, ".")
	}
	return s
}

func printState(orderedIDs []int, idToKey map[int]string, state map[int]*string) {
	// Print all sensor values, one per line, in ascending ID order
	for _, id := range orderedIDs {
		key := idToKey[id]
		valPtr := state[id]

		if valPtr == nil {
			fmt.Printf("%s:NULL\n", key)
		} else {
			// Task examples show one decimal place (e.g., 31.0, 15.5)
			fmt.Printf("%s:%s\n", key, *valPtr)
		}
	}
}
