set default-list
set quiet

[doc: 'init go.work']
work:
  go work init
  go work use -r .

[doc: 'run go test']
test:
  go test -race work

[doc: 'run golangci-lint', no-cd]
lint:
  golangci-lint run ./...

[doc: 'run local docs']
docs:
  go doc -http
