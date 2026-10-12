# CMPE 189 Quiz 3 key

Q1 (50 points): minimum grade, no response needed.

## Q2 (25 points) write a program: the Notes service definition

the quiz gives the first lines (`syntax`, `package motd;`, `option go_package`); the student writes the rest.

```proto
syntax = "proto3";

package motd;
option go_package = "sjsu.edu/motdrpc/motdpb";

service Notes {
  rpc AddNote(AddNoteRequest) returns (AddNoteReply);
}

message AddNoteRequest {
  string email = 1;
  string text = 2;
}

message AddNoteReply {
  bool success = 1;
}
```

full credit needs:

- a `service Notes` block containing `rpc AddNote(...) returns (...);`
- a request message with two string fields, the caller's email and the note text, each with a field number
- a reply message with a bool field, with a field number

the message names are the student's choice as long as the rpc refers to the messages the file declares, and the field numbers are the student's choice as long as each field in a message has a distinct one. the given header lines do not need to be copied, and copying them with a typo costs nothing.

deductions:

- `rpc` line missing the `returns` keyword or the trailing semicolon, or `service`/`message` blocks missing braces: -3
- one field missing its number, or two fields in a message sharing a number: -3
- a field typed as something other than `string`/`bool` (`str`, `boolean`, `int`) where the meaning is still clear: -3
- no field numbers anywhere in the file: -8
- the rpc takes or returns bare scalars (`rpc AddNote(string, string) returns (bool);`) instead of a request and a reply message: -8
- only one message declared: the rpc returns its own request, or the reply is missing: -8
- the email or the note text is missing from the request: -8
- no `service`/`rpc` at all, only messages: -17
- written as Go structs, an interface, JSON, or a REST route instead of a protobuf file: -17

## Q3 (25 points) implement this: the port variable and the motd.ini file

```hcl
variable "port" {
  type    = number
  default = 8080
}

resource "random_password" "token" {
  length  = 16
  special = false
}

resource "local_file" "motd_ini" {
  filename = "${path.module}/config/motd.ini"
  content  = "token = ${random_password.token.result}\nhost = localhost\nport = ${var.port}\n"
}
```

full credit needs:

- `default = 8080` in the variable block (`type = number` is asked for, but see the deductions)
- a `content` attribute on the `local_file` resource
- the token taken from `random_password.token.result`
- the port taken from `var.port`
- the three `key = value` lines in the order and spelling the client reads: `token`, `host`, `port`

a heredoc (`content = <<-EOT ... EOT`) is as good as a quoted string with `\n`. extra whitespace in the ini lines is fine. `"${var.port}"` and `var.port` are both fine inside the string.

deductions:

- `type = number` missing: -3
- `type = "number"` or `type = int`: -3
- a line in the ini file is misspelled or missing (for example no `host` line): -3
- the three lines run together with no newline between them: -3
- the token written as `random_password.token` (no `.result`), or the port as `port` or `variable.port` instead of `var.port`: -3
- `default = "8080"` with `type = number`: -3
- the port hard-coded as `8080` in the file instead of referencing the variable: -8
- the token hard-coded (`token = sekrit123`) instead of referencing the random_password resource: -8
- the file contents put somewhere other than `content` (for example `filename`, or a separate `output`): -8
- no `default` at all, so `tofu apply` prompts for the port: -8
- the variable block declares something other than the port (for example a `token` variable with a literal value), or the `local_file` block is left empty: -17
