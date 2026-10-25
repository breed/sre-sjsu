# CMPE 189 Quiz 4 key

Q1 (50 points): minimum grade, no response needed.

## Q2 (50 points) write a program: print the latest message id from a fetch reply

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
)

type Reply struct {
	Topic    string `json:"topic"`
	LatestID int64  `json:"latest_message_id"`
}

func main() {
	var r Reply
	json.NewDecoder(os.Stdin).Decode(&r)
	fmt.Printf("%s is at message %d\n", r.Topic, r.LatestID)
}
```

alternate solution with `json.Unmarshal` (same struct, one more import):

```go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
)

type Reply struct {
	Topic    string `json:"topic"`
	LatestID int64  `json:"latest_message_id"`
}

func main() {
	data, _ := io.ReadAll(os.Stdin)
	var r Reply
	json.Unmarshal(data, &r)
	fmt.Printf("%s is at message %d\n", r.Topic, r.LatestID)
}
```

full credit needs:

- `package main`, imports for `encoding/json`, `fmt`, and `os` (plus `io` for the `Unmarshal` version), and `func main()`
- a struct with two fields for the topic and the latest id
- the latest id field mapped to the JSON key `latest_message_id`, either with a `json:"latest_message_id"` tag or by naming the field so Go's case-insensitive match finds it
- decoding standard input into the struct: `json.NewDecoder(os.Stdin).Decode(&r)`, or `io.ReadAll(os.Stdin)` followed by `json.Unmarshal(data, &r)`
- printing the two values in the sentence `sports is at message 45`

the struct and field names are the student's choice, the `topic` field needs no tag because the name matches, and ignoring the error from `Decode` is fine.
it is also fine if the quotes are wrong or small things like missing err from result.

minimal credit 15 points:

- has a main function
- has an import section with some of the correct imports
- has a mostly correct print function

points above minimal (must get minimal credit):

- a missing import: -3
- the struct fields are unexported (lowercase) so the decoder cannot fill them: -5
- decodes into the struct but prints a different sentence (extra words, missing the topic or the id): -5
- passes `r` instead of `&r` to `Decode` or `Unmarshal`: -5
- missing json strings: -5
- doesn't read standard input correctly: -5
- parses the JSON by hand with string functions instead of `encoding/json`: -5
- no struct and no decoding: prints the values from a hard-coded string, or only reads the input: -2
