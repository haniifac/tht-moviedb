server:
	go run main.go

postgres:
	docker run --name pg12-movie -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres:12-alpine

createdb:
	docker exec -it pg12-movie createdb --username=root --owner=root movie_db

dropdb:
	docker exec -it pg12-movie dropdb movie_db

newmigrate:
	migrate create -ext sql -dir db/migration -seq $(name)

count ?=
migrateup:
	migrate -path db/migration/ -database "postgresql://root:secret@localhost:5432/movie_db?sslmode=disable" -verbose up $(count)

migratedown:
	migrate -path db/migration/ -database "postgresql://root:secret@localhost:5432/movie_db?sslmode=disable" -verbose down $(count)

sqlc:
	sqlc generate


.PHONY: server newmigrate migrateup migratedown sqlc postgres createdb dropdb