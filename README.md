# here

A small CLI tool that prints the full absolute path of a file.

## Usage

```
here <filename>
```

Given a filename in the current directory, `here` verifies the file exists and prints its complete path.

```
$ here main.go
/Users/you/projects/here/main.go
```

This is useful for piping absolute paths into other commands, copying a full path to the clipboard, or scripting workflows where relative paths aren't enough.

## Install

```
# Build and install to /usr/local/bin
just install

# Or build manually
go build -o here .
cp here /usr/local/bin/here
```

## Build

Requires Go 1.25+.

```
just build      # build binary
just run <file> # run without installing
just test       # run tests
```

## License

MIT
