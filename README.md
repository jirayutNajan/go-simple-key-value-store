# Simple Golang Key-Value store inspired by redis

A simple key-value store server inspired by redis using TCP persistenct connection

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
SET x 88
OK
```

