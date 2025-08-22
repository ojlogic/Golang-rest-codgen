#!/bin/bash
echo ex02 ✅✅✅

cd server
go run main.go > /dev/null 2>&1 & echo $! > /dev/null
cd ../client
sleep 1
cd ../
curl -s --key ../certificates/client/key.pem --cert ../certificates/client/cert.pem --cacert ../certificates/minica.pem -XPOST -H "Content-Type: application/json" -d '{"candyType": "NT", "candyCount": 2, "money": 34}' "https://localhost:3333/buy_candy" | jq .

kill $(lsof -i :3333 | awk 'NR>1 {print $2}' | head -n 1)

echo