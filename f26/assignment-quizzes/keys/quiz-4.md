# CMPE 189 Quiz 4 key

Q1 (50 points): minimum grade, no response needed.

## Q2 (25 points) write a program: print the latest message id from a fetch reply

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

full credit needs:

- `package main`, imports for `encoding/json`, `fmt`, and `os`, and `func main()`
- a struct with two fields for the topic and the latest id
- the latest id field mapped to the JSON key `latest_message_id`, either with a `json:"latest_message_id"` tag or by naming the field so Go's case-insensitive match finds it
- decoding standard input into the struct: `json.NewDecoder(os.Stdin).Decode(&r)`, or `io.ReadAll(os.Stdin)` followed by `json.Unmarshal(data, &r)`
- printing the two values in the sentence `sports is at message 45`

the struct and field names are the student's choice, the `topic` field needs no tag because the name matches, and ignoring the error from `Decode` is fine.

deductions:

- a missing import or a missing `package main`: -3
- the struct fields are unexported (lowercase) so the decoder cannot fill them: -3
- decodes into the struct but prints a different sentence (extra words, missing the topic or the id): -3
- passes `r` instead of `&r` to `Decode` or `Unmarshal`: -3
- the latest id field has no tag and a name the decoder cannot match to `latest_message_id` (`LatestID`, `Latest`): -8
- reads the file by name (`os.Open("reply.json")`) instead of standard input: -8
- parses the JSON by hand with string functions instead of `encoding/json`: -8
- no struct and no decoding: prints the values from a hard-coded string, or only reads the input: -17

## Q3 (25 points) implement the function: `CatchUp`

```go
func (s *Subscriber) CatchUp(ctx context.Context) ([]Message, error) {
	var all []Message
	for {
		batch, err := s.Poll(ctx)
		if err != nil {
			return all, err
		}
		all = append(all, batch...)
		if len(batch) == 0 || s.Lag() == 0 {
			return all, nil
		}
	}
}
```

full credit needs:

- a loop that calls `s.Poll(ctx)` more than once
- every batch appended to one accumulated slice that is returned
- a stop condition: `s.Lag() == 0`, an empty batch, or both
- the error from `Poll` returned instead of polling again

stopping only on an empty batch (one extra request) is fine, and returning `nil` instead of the messages gathered so far on an error is fine.

deductions:

- `append(all, batch)` without the `...`, or accumulating into a slice that is not the one returned: -3
- calls `s.Poll` with `context.Background()` or a new context instead of `ctx`: -3
- returns `nil, err` on the first poll error but keeps looping on later ones, or checks the error after using the batch: -3
- the loop stops after a fixed number of polls (`for i := 0; i < 3; i++`) instead of when caught up: -8
- ignores the error from `Poll` and keeps looping: -8
- returns only the last batch: earlier batches are dropped: -8
- calls `Poll` once and returns its result, no loop: -17
- the loop has no stop condition, so it never returns once caught up: -17
