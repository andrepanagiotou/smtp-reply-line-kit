# smtp-reply-line-kit

Parse raw SMTP reply text into a structured code and message, collapsing multiline continuation blocks into one value.

```go
package main

import (
	"fmt"

	smtp "smtp-reply-line-kit"
)

func main() {
	reply, err := smtp.Parse("250-first line\r\n250 second line")
	if err != nil {
		panic(err)
	}
	fmt.Println(reply.Code)    // 250
	fmt.Println(reply.Message) // "second line"
	fmt.Println(reply.Lines)   // ["first line", "second line"]
}
```

## Why this exists

SMTP servers answer with a status code that may be spread across several lines:

```
250-mail.example.org
250-PIPELINING
250 SIZE 10240000
```

Every line carries the same code, the intermediate lines end with a hyphen, and the final line ends with a space. A client that reads a single line gets only a fragment of the response; a client that reads until a space-terminated line needs to stitch the pieces together and decide which code and which text to surface.

This package makes one clear decision: the reply is valid only if every line carries the same code and only the last line uses the space separator. Anything else is a protocol violation and returns an error. The alternative — accepting mixed codes and picking one — would silently hide a broken server, and callers who want leniency can inspect the raw text themselves.

## API

`Parse(raw string) (Reply, error)` parses a complete reply. `Reply` has three exported fields:

- `Code int` — the three-digit status code shared by every line.
- `Message string` — the text of the final line, which is the summary the server intends the client to show.
- `Lines []string` — the text of each line in order, with the code and separator removed.

## The awkward edge

The separator after the code is exactly one byte. `250  two spaces` has a message of `" two spaces"`, not `"two spaces"`: the first space is the separator, and the second is part of the text. This matters for servers that pad their reply text, and the test suite pins the behaviour down.
