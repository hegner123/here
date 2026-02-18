binary := "here"

run *args:
    go run . {{args}}

test *args:
    go test ./... {{args}}

build:
    go build -o {{binary}} .

install: build
    cp {{binary}} /usr/local/bin/{{binary}} && echo "success"
