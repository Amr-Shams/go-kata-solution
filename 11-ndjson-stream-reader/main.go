package main

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
)

func ReadNDJSON(ctx context.Context, r io.Reader, handle func([]byte) error) error {
	br := bufio.NewReader(r)
	lineNumber := 1
	// can be optimized using a pre allocated buffer
	var overflow []byte
	for {
		select {
		case <-ctx.Done():
			return fmt.Errorf("Line %d: context canceled: %w", lineNumber, ctx.Err())
		default:
		}
		var line []byte
		isOverflow := false
		//read the line
		for {
			// read till the end of the line
			// replace with read bytes
			chunk, err := br.ReadSlice('\n')
			if err != nil {
				if errors.Is(err, bufio.ErrBufferFull) {
					overflow = append(overflow, chunk...)
					isOverflow = true
					continue
				}
				// we hit eof
				if errors.Is(err, io.EOF) {
					// check if there is line in the overflow
					if len(chunk) > 0 {
						overflow = append(overflow, chunk...)
						line = overflow
					}
					// we don't have data  to process exit normal
					break

				}
				return fmt.Errorf("Line %d: %w", lineNumber, err)
			}
			if isOverflow {
				// there no boundaries for overflow slice
				overflow = append(overflow, chunk...)
				line = overflow
			} else {
				line = chunk
			}
			break
		}
		// empty line or nil line
		if len(line) == 0 {
			break
		}
		line = bytes.TrimRight(line, "\r\n")
		if err := handle(line); err != nil {
			return fmt.Errorf("Line %d: %w", lineNumber, err)
		}
		overflow = overflow[:0]
		lineNumber++
	}
	return nil
}

func main() {
	data := `{"id":1}
{"id":2}
{"id":3}`
	r := bytes.NewReader([]byte(data))

	err := ReadNDJSON(context.Background(), r, func(b []byte) error {
		fmt.Printf("Parsed: %s\n", string(b))
		return nil
	})
	if err != nil {
		fmt.Printf("Error: %v\n", err)
	}
}
