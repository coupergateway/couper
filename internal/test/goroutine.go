package test

import (
	"bufio"
	"bytes"
	"io"
	"regexp"
	"runtime/pprof"
	"strconv"
)

// NumGoroutines sums every profile record with filter in its stack: goroutines
// of one function land in separate records while they block at different points.
func NumGoroutines(filter string) (numRoutine int) {
	profile := pprof.Lookup("goroutine")
	profileBuf := &bytes.Buffer{}
	_ = profile.WriteTo(profileBuf, 1)
	pr := bufio.NewReader(profileBuf)

	stackRegex := regexp.MustCompile(`(\d+)\s@\s0x`)
	var recordCount int
	counted := false
	for {
		line, _, readErr := pr.ReadLine()
		if readErr != nil {
			if readErr == io.EOF {
				break
			}
			panic(readErr)
		}
		match := stackRegex.FindSubmatch(line)
		if len(match) > 1 {
			recordCount, _ = strconv.Atoi(string(match[1]))
			counted = false
			continue
		}
		if !counted && bytes.Contains(line, []byte(filter)) {
			numRoutine += recordCount
			counted = true
		}
	}
	return numRoutine
}
