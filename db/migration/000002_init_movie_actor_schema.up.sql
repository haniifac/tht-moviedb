CREATE TABLE "genres"(
    "id" BIGSERIAL PRIMARY KEY,
    "name" VARCHAR UNIQUE NOT NULL
);

CREATE TABLE "movies"(
    "id" BIGSERIAL PRIMARY KEY,
    "title" VARCHAR NOT NULL,
    "year" SMALLINT NOT NULL,
    "genre_id" BIGINT NOT NULL
);

CREATE TABLE "actors"(
    "id" BIGSERIAL PRIMARY KEY,
    "name" VARCHAR NOT NULL
);

-- Bridge table many-many movie and actor
CREATE TABLE "casts"(
    "movie_id" BIGINT NOT NULL,
    "actor_id" BIGINT NOT NULL,
    PRIMARY KEY ("movie_id", "actor_id")
);

-- Add  key constraints
ALTER TABLE "movies" ADD CONSTRAINT "movies_genres_fk" FOREIGN KEY ("genre_id") REFERENCES "genres" ("id");
ALTER TABLE "casts" ADD CONSTRAINT "casts_movies_fk" FOREIGN KEY ("movie_id") REFERENCES "movies" ("id");
ALTER TABLE "casts" ADD CONSTRAINT "casts_actors_fk" FOREIGN KEY ("actor_id") REFERENCES "actors" ("id");