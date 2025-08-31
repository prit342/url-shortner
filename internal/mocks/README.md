# Mocks

This folder contains Go mock implementations generated for testing purposes.

Mocks are generated using [GoMock](https://github.com/uber-go/mock) via the `mockgen` tool. To regenerate mocks, run:

```sh
make gen-mocks
```

This will use the Makefile target to generate mocks from the interfaces defined in `internal/store/store.go` and place them in this directory.

**Note:** Do not manually edit files in this folder. They are auto-generated and will be overwritten.
