// Package replyrate computes the reply rate of each step of a cold outreach sequence, with a 95% Wilson range.
package replyrate

import (
	"encoding/csv"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Step is one sequence step with its counts.
type Step struct {
	Name     string
	Sent     int
	Replies  int
	Positive int
}

// Rate is replies / sent (0 when nothing was sent).
func (s Step) Rate() float64 {
	if s.Sent == 0 {
		return 0
	}
	return float64(s.Replies) / float64(s.Sent)
}

// Wilson returns the 95% Wilson score interval for replies out of sent.
func Wilson(replies, sent int) (lo, hi float64) {
	if sent == 0 {
		return 0, 0
	}
	const z = 1.96
	n := float64(sent)
	p := float64(replies) / n
	d := 1 + z*z/n
	c := p + z*z/(2*n)
	m := z * math.Sqrt(p*(1-p)/n+z*z/(4*n*n))
	return (c - m) / d, (c + m) / d
}

// FromCSV reads rows step,sent,replies[,positive]. A header row is required. Rows with the same step name are added together.
func FromCSV(r io.Reader) ([]Step, error) {
	cr := csv.NewReader(r)
	cr.TrimLeadingSpace = true
	rows, err := cr.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) < 2 {
		return nil, fmt.Errorf("need a header row and at least one step")
	}
	col := map[string]int{}
	for i, h := range rows[0] {
		col[strings.ToLower(strings.TrimSpace(h))] = i
	}
	for _, need := range []string{"step", "sent", "replies"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("missing column %q", need)
		}
	}
	idx := map[string]int{}
	var out []Step
	for ln, row := range rows[1:] {
		get := func(name string) (int, error) {
			i, ok := col[name]
			if !ok || i >= len(row) || strings.TrimSpace(row[i]) == "" {
				return 0, nil
			}
			v, err := strconv.Atoi(strings.TrimSpace(row[i]))
			if err != nil || v < 0 {
				return 0, fmt.Errorf("line %d: %s must be a whole number, got %q", ln+2, name, row[i])
			}
			return v, nil
		}
		sent, err := get("sent")
		if err != nil {
			return nil, err
		}
		rep, err := get("replies")
		if err != nil {
			return nil, err
		}
		pos, err := get("positive")
		if err != nil {
			return nil, err
		}
		if rep > sent {
			return nil, fmt.Errorf("line %d: replies (%d) exceed sent (%d)", ln+2, rep, sent)
		}
		if pos > rep {
			return nil, fmt.Errorf("line %d: positive (%d) exceed replies (%d)", ln+2, pos, rep)
		}
		name := strings.TrimSpace(row[col["step"]])
		if i, ok := idx[name]; ok {
			out[i].Sent += sent
			out[i].Replies += rep
			out[i].Positive += pos
			continue
		}
		idx[name] = len(out)
		out = append(out, Step{name, sent, rep, pos})
	}
	sort.SliceStable(out, func(i, j int) bool { return naturalLess(out[i].Name, out[j].Name) })
	return out, nil
}

func naturalLess(a, b string) bool {
	x, e1 := strconv.Atoi(a)
	y, e2 := strconv.Atoi(b)
	if e1 == nil && e2 == nil {
		return x < y
	}
	return a < b
}

// Report formats the steps as a table with a total row.
func Report(steps []Step) string {
	var sb strings.Builder
	totalReplies := 0
	tot := Step{Name: "ALL"}
	for _, s := range steps {
		totalReplies += s.Replies
		tot.Sent += s.Sent
		tot.Replies += s.Replies
		tot.Positive += s.Positive
	}
	fmt.Fprintf(&sb, "%-6s %6s %8s %10s %-16s %9s %13s\n", "step", "sent", "replies", "reply_rate", "95% range", "positive", "share_replies")
	line := func(s Step) {
		lo, hi := Wilson(s.Replies, s.Sent)
		share := "n/a"
		if totalReplies > 0 {
			share = fmt.Sprintf("%.1f%%", 100*float64(s.Replies)/float64(totalReplies))
		}
		fmt.Fprintf(&sb, "%-6s %6d %8d %9.1f%% %-16s %9d %13s\n", s.Name, s.Sent, s.Replies, 100*s.Rate(),
			fmt.Sprintf("%.1f%% to %.1f%%", 100*lo, 100*hi), s.Positive, share)
	}
	for _, s := range steps {
		line(s)
	}
	if len(steps) > 1 {
		line(tot)
	}
	return strings.TrimRight(sb.String(), "\n") + "\n"
}
