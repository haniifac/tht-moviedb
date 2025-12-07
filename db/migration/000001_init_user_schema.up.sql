-- Create the user table
CREATE TABLE "users" (
  "id" BIGSERIAL PRIMARY KEY,
  "email" VARCHAR UNIQUE NOT NULL,
  "name" VARCHAR NOT NULL,
  "date_of_birth" TIMESTAMPTZ NOT NULL DEFAULT now(),
  "hashed_password" VARCHAR NOT NULL
);

