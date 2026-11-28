package lrc

import (
	"regexp"
	"strconv"
	"strings"
	"time"
)

type Line struct {
	Time time.Duration
	Text string
}

var lineRegex = regexp.MustCompile(`^\[(\d+):(\d+)(?:\.(\d+))?\](.*)`)

func Parse(text string) []Line {
	var lines []Line
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		matches := lineRegex.FindStringSubmatch(line)
		if len(matches) == 0 {
			continue
		}
		min, _ := strconv.Atoi(matches[1])
		sec, _ := strconv.Atoi(matches[2])
		ms := 0
		if matches[3] != "" {
			val := matches[3]
			if len(val) == 2 {
				val += "0"
			} else if len(val) > 3 {
				val = val[:3]
			}
			ms, _ = strconv.Atoi(val)
		}
		d := time.Duration(min)*time.Minute + time.Duration(sec)*time.Second + time.Duration(ms)*time.Millisecond
		lines = append(lines, Line{Time: d, Text: strings.TrimSpace(matches[4])})
	}
	return lines
}

func Active(lines []Line, at time.Duration) int {
	active := -1
	for i, line := range lines {
		if at >= line.Time {
			active = i
		} else {
			break
		}
	}
	return active
}
