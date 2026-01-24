для запуска тестов: 
```sh
export EZPOS_TERMINAL_URL="http://192.168.0.1:80"
go test -v ./client/...
```

генерация клиента: 
```sh
ogen --target client --package ezpos --clean _oas/ezpos.yaml
```