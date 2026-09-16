# CMPE 189 Quiz 3 key

Q1 (50 points): minimum grade, no response needed.

## Q2 (25 points) write a program: the Notes service definition

```proto
syntax = "proto3";

package notes;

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

- `syntax = "proto3";`
- a `package` line
- a `service Notes` block containing `rpc AddNote(...) returns (...);`
- a request message with two string fields, the caller's email and the note text, each with a field number
- a reply message with a bool field, with a field number

the message names are the student's choice as long as the rpc refers to the messages the file declares, and the field numbers are the student's choice as long as each field in a message has a distinct one. `option go_package` is not required.

deductions:

- missing or misspelled `syntax = "proto3";`: -3
- missing `package` line: -3
- one field missing its number, or two fields in a message sharing a number: -3
- a field typed as something other than `string`/`bool` (`str`, `boolean`, `int`) where the meaning is still clear: -3
- no field numbers anywhere in the file: -8
- the rpc takes or returns bare scalars (`rpc AddNote(string, string) returns (bool);`) instead of a request and a reply message: -8
- only one message declared: the rpc returns its own request, or the reply is missing: -8
- the email or the note text is missing from the request: -8
- no `service`/`rpc` at all, only messages: -17
- written as Go structs, an interface, JSON, or a REST route instead of a protobuf file: -17

## Q3 (25 points) fix the bug: separating the tiers

four things are wrong. the fixed configuration is:

```hcl
resource "docker_container" "mysql" {
  name  = "motd-mysql"
  image = docker_image.mysql.image_id
  env   = ["MYSQL_ROOT_PASSWORD=${random_password.db.result}"]
  networks_advanced {
    name = "motd_data"
  }
}

resource "docker_container" "service" {
  name  = "motd-service"
  image = docker_image.service.image_id
  env   = ["DB_PASSWORD=${random_password.db.result}"]
  networks_advanced {
    name = "motd_svc"
  }
  networks_advanced {
    name = "motd_data"
  }
}

resource "docker_container" "frontend" {
  name  = "motd-frontend"
  image = docker_image.frontend.image_id
  ports {
    internal = 8080
    external = 8080
  }
  networks_advanced {
    name = "motd_svc"
  }
}
```

the bugs:

1. **the service is not on `motd_data`.** it has no route to MySQL and no DNS name for it, so nothing works. fix: add a second `networks_advanced` block naming `motd_data` to the service container (the blank lines in the listing are there for it). not fixed: **-17**
2. **the frontend is on `motd_data`.** the web tier can reach the database directly, which is the separation the lab exists to build. fix: delete the frontend's `networks_advanced` block for `motd_data`. not fixed: **-8**
3. **the frontend has `DB_PASSWORD` in its `env`.** the tier exposed to the internet is holding database credentials. fix: delete that `env` line. not fixed: **-8**
4. **MySQL publishes 3306 on the host.** nothing in the deployment connects to the database from the host. fix: delete the `ports` block from the mysql container. not fixed: **-3**

full credit needs all four. a student who marks a bug and describes the fix in words next to it gets credit for it; the fix does not have to be written as valid HCL.

deductions on top of the bugs above:

- deletes the frontend's `ports` block, so nothing is reachable from the host: -3
- publishes the service's gRPC port to the host without being asked: -3
- moves MySQL onto `motd_svc`, or puts all three containers on one network: -8
- deletes the service's `DB_PASSWORD`, leaving the tier that talks to MySQL without the password: -8
