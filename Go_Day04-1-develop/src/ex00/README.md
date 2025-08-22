#### 1. Инициализировал модуль
```go mod init ex00```
#### 2. Скопировал код swagger в candy_server.yaml
#### 3. Создал ./api/api_gen.go
#### 4. Установил oapi-codgen ```go install github.com/deepmap/oapi-codegen/cmd/oapi-codegen@latest```
#### 5. Сгенерировал код сервера ```oapi-codegen -package api -generate server -o api/api_gen.go candy_server.yaml```
#### 6. Написал структуру Server для обработки http запросов  handlers.go
#### 7. Написал структуру CandyOrder для парсинга тела запроса из формата json в go структуры  handlers.go 
#### 8. Написал бизнес логику ответа на запрос путем реализации обработчика BuyCandy (ответ в формате json) handlers.go