# Learn Go with tests and algorithms

## Get documentation in Go
```bash
go help mod
go help modules
```
## Run test with Logs
```bash
go test -v
```

## Writing test
- It needs to be in a file with a name like `xxx_test.go`
- The test function must start with the word `Test`
- The test function takes one argument only `t *testing.T` - is "hook" into the testing framework to do things like `t.Fail()` when you want to fail
- To use the `*testing.T` type, you need to `import "testing"`, like wee did with `fmt` in other file
