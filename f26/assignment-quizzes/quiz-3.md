---
quiz: 3
---

1. (50 points) 50 points minimum. (You don't need to do anything for this question.)

2. (25 points) Write the protocol buffers definition for a `Notes` service. The service has one RPC, `AddNote`, that takes the email of the caller and the text of the note, and replies with whether the note was added. Write the whole file: the syntax line, the package, the service, and the messages the RPC uses.

\newpage

3. (25 points) The configuration below runs the three tiers of the MoTD service: the frontend reaches the service over `motd_svc`, the service reaches MySQL over `motd_data`, and only the frontend is published to the host. As written the service cannot reach the database, and the tiers are not separated. Cross out what does not belong and write in what is missing.

   ```hcl
   resource "docker_container" "mysql" {
     name  = "motd-mysql"
     image = docker_image.mysql.image_id
     env   = ["MYSQL_ROOT_PASSWORD=${random_password.db.result}"]
     ports {
       internal = 3306
       external = 3306
     }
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


   }
   resource "docker_container" "frontend" {
     name  = "motd-frontend"
     image = docker_image.frontend.image_id
     env   = ["DB_PASSWORD=${random_password.db.result}"]
     ports {
       internal = 8080
       external = 8080
     }
     networks_advanced {
       name = "motd_svc"
     }
     networks_advanced {
       name = "motd_data"
     }
   }
   ```
