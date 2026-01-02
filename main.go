package main

import (
	"encoding/csv"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)


func main() {
	csvFilename := flag.String("csv", "problems.csv", "a csv file in the format of 'question,answer'")
	timerLimit := flag.Int("limit", 30, "the time limit for the quiz in seconds")
	flag.Parse()
	
	file, err := os.Open(*csvFilename)
	if err != nil {
		exit(fmt.Sprintf("Failed to open the CSV file: %s\n", *csvFilename))
		os.Exit(1)
	}	
	r := csv.NewReader(file)
	lines, err := r.ReadAll()
	if err != nil {
		exit("Failed to parse the provided CSV file.")
	}

	problems := parselines(lines)

	timer := time.NewTimer(time.Duration(*timerLimit) * time.Second)
		correct := 0

		problemsLoop:
	for i, p := range problems {
		fmt.Printf("Problem #%d: %s = \n", i+1, p.q)
		answerChan := make(chan string)
		go func() {
			var answer string
			fmt.Scanf("%s\n", &answer)
			answerChan <- answer
		}()

		select {
		case <-timer.C:
			fmt.Println()
			break problemsLoop
			case answer := <-answerChan:
		if answer == p.a {
			correct++
		} 
		}

		}
	fmt.Printf("You scored %d out of %d.\n", correct, len(problems))
	}

func parselines(lines [][]string) []problem {
	ret := make([]problem, len(lines))
	for i, line := range lines {
		ret[i] = problem{q: line[0], a: strings.TrimSpace(line[1])}
	}
	return ret
	
}
type problem struct {
	q string
	a   string
}
func exit(msg string) {
	fmt.Println(msg)
	os.Exit(1)
}
