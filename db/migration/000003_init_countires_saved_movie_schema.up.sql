CREATE TABLE "countries"(
    "code" CHAR(2) PRIMARY KEY,
    "name" VARCHAR NOT NULL
);

CREATE TABLE "movie_availability"(
    "movie_id" BIGINT NOT NULL,
    "country_code" CHAR(2) NOT NULL,
    PRIMARY KEY ("movie_id", "country_code")
);

CREATE TABLE "saved_movies"(
    "user_id" BIGINT NOT NULL,
    "movie_id" BIGINT NOT NULL,
    "date_added " TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY ("user_id", "movie_id")
);

ALTER TABLE "movie_availability" ADD CONSTRAINT "movie_availability_movies_fk" FOREIGN KEY ("movie_id") REFERENCES "movies" ("id");
ALTER TABLE "movie_availability" ADD CONSTRAINT "movie_availability_countries_fk" FOREIGN KEY ("country_code") REFERENCES "countries" ("code");
ALTER TABLE "saved_movies" ADD CONSTRAINT "saved_movies_movies_fk" FOREIGN KEY ("movie_id") REFERENCES "movies" ("id");
ALTER TABLE "saved_movies" ADD CONSTRAINT "saved_movies_users_fk" FOREIGN KEY ("user_id") REFERENCES "users" ("id");

