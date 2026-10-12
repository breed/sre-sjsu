---
quiz: 3
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (25 points) Write the protocol buffers definition for a `Notes` service. The service has one RPC, `AddNote`, that takes the email of the caller and the text of the note, and replies with whether the note was added. Write the whole proto file. The first lines are given below.

   ```proto
   syntax = "proto3";

   package motd;
   option go_package = "sjsu.edu/motdrpc/motdpb";
   ```

\newpage

3. (25 points) The OpenTofu skeleton below is missing two things. Complete the `port` variable so it is a number that defaults to `8080`, and complete the `local_file` resource so it writes a `config/motd.ini` containing the generated token, the host `localhost`, and the port, in the format the `mymotd` client reads:

   ```
   token = sekrit123
   port = 8080
   ```

   Write the missing lines in the blank space inside each block.

   ```hcl












   resource "random_password" "token" {
     length  = 16
     special = false
   }

   resource "local_file" "motd_ini" {
     filename = "${path.module}/config/motd.ini"










   ```
