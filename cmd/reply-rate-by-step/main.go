// Command reply-rate-by-step reads step,sent,replies[,positive] rows from a CSV (or stdin) and prints the reply rate of each sequence step.
package main

import (
	"fmt"
	"io"
	"os"

	replyrate "github.com/jaizendra-netizen/reply-rate-by-step"
)

func main() {
	var in io.Reader = os.Stdin
	if len(os.Args) > 1 {
		if os.Args[1] == "-h" || os.Args[1] == "--help" {
			fmt.Fprintln(os.Stderr, "usage: reply-rate-by-step [steps.csv]   (columns: step,sent,replies[,positive]; reads stdin if no file)\nMore: https://www.onegtmlab.dev/glossary/outbound-sales")
			os.Exit(2)
		}
		f, err := os.Open(os.Args[1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(2)
		}
		defer f.Close()
		in = f
	}
	steps, err := replyrate.FromCSV(in)
	if err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
	fmt.Print(replyrate.Report(steps))
}
