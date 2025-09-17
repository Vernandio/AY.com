@echo off
title Run AY.com Services
color 0A

echo Starting Flask...
start cmd /k "cd flask-service && python Flask.py"

echo Starting Thread Gateway...
start cmd /k "cd thread-service && go run cmd/main.go"

echo Starting User Service...
start cmd /k "cd user-service && go run cmd/main.go"

echo Starting User Service...
start cmd /k "cd user-service && go run rabbitmq/worker.go"

echo Starting Message Service...
start cmd /k "cd message-service && go run cmd/main.go"

echo Starting Notification Service...
start cmd /k "cd notification-service && go run cmd/main.go"

echo Starting Community Service...
start cmd /k "cd community-service && go run cmd/main.go"

echo Starting Admin Service...
start cmd /k "cd admin-service && go run cmd/main.go"

echo Starting API Gateway...
start cmd /k "cd api-gateway && go run cmd/main.go"

echo All services launched!
pause
