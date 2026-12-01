// Package smtp_reply_line_kit parses SMTP reply lines into structured codes and messages.
//
// SMTP replies are line-oriented and may span multiple lines using the
// continuation syntax: all lines except the last start with the same code
// followed by a hyphen ("250-"), and the final line uses a space ("250 ").
// This package collapses such a block into a single Reply value.
package smtp_reply_line_kit

import (
	"errors"
	"strconv"
	"strings"
)

// Reply is a parsed SMTP reply. Code is the three-digit status code shared by
// every line in the block. Message is the text of the final line only, because
// that is the human-readable summary the server intends the client to show.
// Lines holds the text of each line in order, with the code and separator
// stripped, so callers that need per-line detail (for example, enhanced status
// codes) can still get it.
type Reply struct {
	Code    int
	Message string
	Lines   []string
}

// errEmpty is returned by Parse when given no input. A zero-length reply is
// not a valid SMTP reply, so we signal it rather than returning a zero Reply
// that could be mistaken for a real "000" code.
var errEmpty = errors.New("smtp_reply_line_kit: empty reply")

// Parse reads a complete SMTP reply from raw text and returns a Reply.
//
// The input may be a single line ("250 OK") or a multiline block
// ("250-first\r\n250 second"). Lines are separated by \n; a trailing \r is
// tolerated because SMTP uses CRLF line endings. Blank lines are ignored so
// that a trailing newline does not produce a spurious empty line.
//
// Every line in a block must carry the same code, and every line except the
// last must use the '-' continuation separator. If any line is malformed or
// the codes disagree, Parse returns an error. This strictness is deliberate:
// a reply that mixes codes is a protocol violation, and guessing which code
// the server meant would hide a real problem.
func Parse(raw string) (Reply, error) {
	var out Reply

	lines := splitLines(raw)
	if len(lines) == 0 {
		return out, errEmpty
	}

	out.Lines = make([]string, 0, len(lines))
	for i, line := range lines {
		code, text, last, err := parseLine(line)
		if err != nil {
			return Reply{}, err
		}

		// The code is fixed by the first line and must not change.
		if i == 0 {
			out.Code = code
		} else if code != out.Code {
			return Reply{}, errors.New("smtp_reply_line_kit: inconsistent reply codes")
		}

		// Only the final line may use the space separator.
		if last && i != len(lines)-1 {
			return Reply{}, errors.New("smtp_reply_line_kit: continuation after final line")
		}
		if !last && i == len(lines)-1 {
			return Reply{}, errors.New("smtp_reply_line_kit: reply ends with continuation")
		}

		out.Lines = append(out.Lines, text)
	}

	out.Message = out.Lines[len(out.Lines)-1]
	return out, nil
}

// splitLines splits on '\n' and drops a trailing '\r' from each line. Empty
// lines are skipped so that a trailing newline on otherwise valid input does
// not look like a malformed line.
func splitLines(raw string) []string {
	parts := strings.Split(raw, "\n")
	out := parts[:0]
	for _, p := range parts {
		p = strings.TrimSuffix(p, "\r")
		if p == "" {
			continue
		}
		out = append(out, p)
	}
	return out
}

// parseLine decodes one reply line. It returns the numeric code, the message
// text with the code and separator removed, and whether the line used the
// final-line separator (space) rather than the continuation separator (hyphen).
func parseLine(line string) (code int, text string, last bool, err error) {
	if len(line) < 4 {
		return 0, "", false, errors.New("smtp_reply_line_kit: reply line too short")
	}

	// The first three bytes must be ASCII digits. strconv.Atoi would accept
	// leading '+' or '-' and surrounding space, so we check the bytes first.
	for i := 0; i < 3; i++ {
		if line[i] < '0' || line[i] > '9' {
			return 0, "", false, errors.New("smtp_reply_line_kit: reply code is not numeric")
		}
	}

	sep := line[3]
	switch sep {
	case '-':
		last = false
	case ' ':
		last = true
	default:
		return 0, "", false, errors.New("smtp_reply_line_kit: invalid reply separator")
	}

	code, err = strconv.Atoi(line[:3])
	if err != nil {
		// Unreachable given the digit check above, but Atoi is the natural
		// way to convert and we do not want to ignore its error.
		return 0, "", false, err
	}

	return code, line[4:], last, nil
}
