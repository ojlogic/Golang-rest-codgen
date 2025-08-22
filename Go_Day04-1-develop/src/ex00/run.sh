#!/bin/bash

echo ex00 ✅

go run main.go > /dev/null 2>&1 & 

# Делаю небольшую паузу, чтобы сервер успел стартовать
sleep 1

# Запускаю тесты
echo
echo "test_1"
echo "request body: '{"money": 20, "candyType": "AA", "candyCount": 1}'" 
curl -s -XPOST -H "Content-Type: application/json" -d '{"money": 20, "candyType": "AA", "candyCount": 1}' http://127.0.0.1:3333/buy_candy | jq .
echo

echo "test_2"
echo "request body: '{"money": 46, "candyType": "YR", "candyCount": 2}'"
curl -s -XPOST -H "Content-Type: application/json" -d '{"money": 46, "candyType": "YR", "candyCount": 2}' http://127.0.0.1:3333/buy_candy | jq .
echo

echo "test_3"
echo "request body: '{"money": -3, "candyType": "YR", "candyCount": 2}'"
curl -s -XPOST -H "Content-Type: application/json" -d '{"money": -3, "candyType": "YR", "candyCount": 2}' http://127.0.0.1:3333/buy_candy | jq .
echo

echo "test_4"
echo "request body: '{"money": 46, "candyType": "FE", "candyCount": 2}'"
curl -s -XPOST -H "Content-Type: application/json" -d '{"money": 46, "candyType": "FE", "candyCount": 2}' http://127.0.0.1:3333/buy_candy | jq .
echo

kill $(lsof -i :3333 | awk 'NR>1 {print $2}' | head -n 1)

echo