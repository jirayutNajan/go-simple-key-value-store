# Simple Golang Key-Value store inspired by redis

A simple key-value store server inspired by redis using TCP persistent connection

## How to run
```sh
git clone https://github.com/jirayutNajan/go-simple-key-value-store
go run .

# client
nc localhost 6379
SET x
Error: wrong input format
SET x 88
OK
GET x
88
SET x EX 99
Error: wrong input format: CMD [key] [value] [opt] [value]
SET x eiei EX 20
OK
TTL x
18
GET x
eiei
OK
```

## Commands
| Command | Description | Response |
| --- | --- | --- |
| SET \[key] \[value] EX \[ttl] | set value by key with optional expired ttl | OK |
| GET \[key] | get key | \[value] \|\| (nil) |
| TTL \[key] | get ttl of the key | \[ttl\ \|\| (nil) |
