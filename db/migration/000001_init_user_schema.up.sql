-- Create the user table
CREATE TABLE "users" (
  "id" BIGSERIAL PRIMARY KEY,
  "name" VARCHAR NOT NULL,
  "date_of_birth" TIMESTAMPTZ NOT NULL DEFAULT now()
);

