รัน docker compose โดยใช้คำสั่ง
docker compose -f docker-compose.yml up -d
docker compose -f docker-compose.mysql.yml up -d

database mongodb = localhost:8081
	username: admin
	pass: admin

database mysql = localhost:8082 or 8080
	server: mysql
	username: gameuser
	password: gamepass
	database: game_logs

ใช้คำสั่ง go run main.go ใน terminal ทั้ง 4  path
	api-gateway/
	api-gateway/config-service
	api-gateway/item-service
	api-gateway/player-service

เส้น api 
	localhost:8080/api/config
	localhost:8080/api/config/
	localhost:8080/api/items
	localhost:8080/api/items/
	localhost:8080/api/players
	localhost:8080/api/players/