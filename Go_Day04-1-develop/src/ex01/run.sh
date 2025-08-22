#!/bin/bash
echo ex01 ✅✅

# Компилирую 
cd server
go run main.go > /dev/null 2>&1 & 
cd ../client
sleep 1
go run main.go -k AA -c 2 -m 50 || exit 1 
cd ../
sleep 1

# Исправленная команда kill (убираем лишний `l`)
kill $(lsof -i :3333 | awk 'NR>1 {print $2}' | head -n 1)

echo
