title: Terraforming my MoTD
points: 10
assignment_group: Assignments
submission_types: online_text_entry
published: true

**Topic:** Infrastructure as Code with OpenTofu

**Weight:** Take-Home Lab (10 points)

**Assigned Reading:** [Tasting OpenTofu, Chapter 3: A Database of Sayings](https://gorgo.dev/opentofu/tasting/ch03.html)

**Due:** Wednesday, September 23, 2026 at 1:00 PM

**Questions and issues:** post to [Discussion: Terraforming my MoTD](https://sjsu.instructure.com/courses/1632479/discussion_topics/5933709)

---

## 1. Objective

In Chapter 3 you saw a complete OpenTofu configuration bring up a MySQL database seeded with 3,600 sayings and a Go web server that serves one of them based on the current time. In this lab you will build a **personalized message-of-the-day service** with the same structure: OpenTofu manages the network, volume, database container, and web container; a seed file initializes the database; and a small Go application serves the content.

The twist: instead of a database of sayings, **your database holds a single row containing your current message of the day**, and you can update it remotely with an authenticated REST request.

## 2. What You Are Building

Create a `motd` directory in your GitHub repo, structured like the chapter's `database` directory:

```
motd/
├── versions.tf         provider declarations
├── variables.tf        variables (port, etc.)
├── *.tf                your resource definitions
├── app/
│   ├── main.go         web server
│   ├── Dockerfile
│   ├── go.mod
│   └── mymotd/
│       └── main.go     command-line client (see section 5)
└── seed/
    └── 001-message.sql seed file
```

Follow the chapter's architecture: a user-defined Docker network, a named volume for MySQL data, a `mysql:8.4` container with a healthcheck and `wait = true`, a seed directory bind-mounted at `/docker-entrypoint-initdb.d`, a randomly generated database password marked `sensitive`, and a Go web container built from `motd/app`. You will not need the sayings module or the 3,600-row seed generation — your seed is much simpler.

## 3. The Database

- Database `motd` with a table holding **a single row**: your message of the day.
- When the database is first set up, the seed file initializes that row to the message **`No plans`**.
- As in the chapter, the seed loads through MySQL's init directory, so a fresh volume starts with `No plans`.

## 4. The Web Service

Your Go web server (in `motd/app`) supports two things:

1. **`GET /`** — the top webpage shows the current message of the day, read from the database.
2. **`POST /message`** — takes a JSON body containing a `token` and a `message`:

        {"token": "sekrit123", "message": "Study for the midterm"}

    If the token matches the token configured in `~/.config/motd.ini`, the message in the database is updated (and subsequent requests to `/` show the new message). If the token does not match, the message is **not** updated and the server responds with an error status.

The server needs to get the token to use from your OpenTofu configuration.
Generate the token using the **random_password** resource like the database password is generated.
You will also need to get the token into a `motd.ini` file to be used by the client.
Make OpenTofu generate `motd.ini` in a config directory --- `config/motd.ini` --- that can be copied to `~/.config/motd.ini` before you run your client.

**Continue to use the `port` terraform variable from the example in the book.**
We will change the port number for testing, so make sure that you don't change the name and that you continue to use that variable.

## 5. The `mymotd` Command-Line Client

Write a Go command-line program called **`mymotd`** in a `motd/app` subdirectory (`motd/app/mymotd`).
It will run outside of the docker container
It:

- reads `~/.config/motd.ini` for the keys **`token`**, **`host`**, and **`port`** (use exactly those key names), for example:

        token = sekrit123
        host = localhost
        port = 8080

- takes the new message on the command line, and
- generates the REST request: a `POST` to `http://host:port/message` with the JSON body from section 4.

Example session:

```
$ cd motd
$ tofu init
$ tofu apply
$ cp config/motd.ini ~/.config/motd.ini
$ curl localhost:8080/
No plans
$ go run app/mymotd/main.go "Study for the midterm"
$ curl localhost:8080/
Study for the midterm
```

## 6. What to Submit

Push the `motd` directory to your GitHub assignment repo. Submit as your Canvas text entry only the GitHub commit hash you want graded.
