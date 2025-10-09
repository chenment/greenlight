# Getting Started

## Project Setup and Skeleton Structure
Porject directory:
```
.
├── bin
├── cmd
│ └── api
│ └── main.go
├── internal
├── migrations
├── remote
├── go.mod
└── Makefile
```


The directory name `internal` carries a special meaning and
behavior in Go: any packages which live under this directory can only be imported by code
inside the parent of the `internal` directory. In our case, this means that any packages which
live in `internal` can only be imported by code inside our `greenlight` project directory.

Or, looking at it the other way, this means that any packages under internal cannot be
imported by code outside of our project.

## A Basic HTTP Server


#### JSON charset
```
Content-Type: application/json
```
You might have come across other JSON APIs which send responses with the header `Content-Type: application/json; charset=utf-8`.

The [JSON RFC](https://datatracker.ietf.org/doc/html/rfc8259#section-8.1) states:
> JSON text exchanged between systemsthat are not part of a closed ecosystem MUST be
encoded using UTF-8.

The RFC also [explicitly notes](https://datatracker.ietf.org/doc/html/rfc8259#page-11) that the application/json media type does not have a
charset parameter defined, which means that it is technically incorrect to include one too.

Basically, in our application a charset parameter serves no purpose, and it’s safe (and alsocorrect) to not include one in our Content-Type: application/json header.


## API Endpoints and RESTful Routing
