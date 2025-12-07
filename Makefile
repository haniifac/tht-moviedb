PG_CONTAINER=pg12-movie
DB_NAME=movie_db
DB_USER=root

server:
	go run main.go

postgres:
	docker run --name $(PG_CONTAINER) -e POSTGRES_USER=root -e POSTGRES_PASSWORD=secret -p 5432:5432 -d postgres:12-alpine

createdb:
	docker exec -it $(PG_CONTAINER) createdb --username=root --owner=root $(DB_NAME)

seed_first:
	make seed_users

seed_second:
	make seed_genres_actor
	make seed_movies
	make seed_cast

seed_third:
	make seed_countries
	make seed_movies_availability
	make seed_saved_movies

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

.PHONY: seed_users # first migration seed
.PHONY: seed_genres_actor seed_movies seed_cast # second migration seed
.PHONY: seed_countries seed_movies_availability seed_saved_movies # third migration seed

# This is the helper for migration script
seed_genres_actor:
	@echo "Applying db/seeds/seed_genres_actor.sql..."
	docker exec -i $(PG_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/seeds/seed_genres_actor.sql

seed_movies:
	@echo "Applying db/seeds/seed_movies.sql..."
	docker exec -i $(PG_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/seeds/seed_movies.sql

seed_cast:
	@echo "Applying db/seeds/seed_casts.sql..."
	docker exec -i $(PG_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/seeds/seed_casts.sql

seed_countries:
	@echo "Applying db/seeds/seed_countries.sql..."
	docker exec -i $(PG_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/seeds/seed_countries.sql

seed_movies_availability:
	@echo "Applying db/seeds/seed_movies_availability.sql..."
	docker exec -i $(PG_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/seeds/seed_movies_availability.sql

seed_users:
	@echo "Applying db/seeds/seed_users.sql..."
	docker exec -i $(PG_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/seeds/seed_users.sql

seed_saved_movies:
	@echo "Applying db/seeds/seed_saved_movies.sql..."
	docker exec -i $(PG_CONTAINER) psql -U $(DB_USER) -d $(DB_NAME) < db/seeds/seed_saved_movies.sql
